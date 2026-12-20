package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"

	"promodisplay/internal/storage"
	"promodisplay/internal/store"
)

// Developer console API for the Space that keeps promo pictures, and the picture write order.
// The secret key is stored encrypted and is never sent back.

var (
	regionName = regexp.MustCompile(`^[A-Za-z0-9-]{2,20}$`)
	bucketName = regexp.MustCompile(`^[a-z0-9-]{3,63}$`)
)

// errUpload means the Space refused a picture upload. The reason is logged; the client gets the picture message.
var errUpload = errors.New("picture upload failed")

const storageNotSet = "Picture storage is not set up. The developer sets it in the console."

type storageDTO struct {
	Endpoint    string `json:"endpoint"`
	Region      string `json:"region"`
	Bucket      string `json:"bucket"`
	AccessKey   string `json:"access_key"`
	SecretSaved bool   `json:"secret_saved"`
	Configured  bool   `json:"configured"`
}

// toStorageDTO is for saved settings. Nothing saved is the zero value: all empty, configured false.
func toStorageDTO(v store.StorageSettings) storageDTO {
	return storageDTO{
		Endpoint: v.Endpoint, Region: v.Region, Bucket: v.Bucket, AccessKey: v.AccessKey,
		SecretSaved: v.SecretEnc != "", Configured: true,
	}
}

func (s *Server) getStorage(w http.ResponseWriter, r *http.Request) {
	v, err := s.store.GetStorageSettings(r.Context())
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusOK, storageDTO{})
		return
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toStorageDTO(v))
}

// saveStorage saves the Space setup. A blank secret key keeps the saved one; a first save needs a secret.
func (s *Server) saveStorage(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Endpoint  string `json:"endpoint"`
		Region    string `json:"region"`
		Bucket    string `json:"bucket"`
		AccessKey string `json:"access_key"`
		SecretKey string `json:"secret_key"`
	}
	if !decode(w, r, &in) {
		return
	}
	in.Endpoint = strings.TrimSpace(in.Endpoint)
	in.Region = strings.TrimSpace(in.Region)
	in.Bucket = strings.TrimSpace(in.Bucket)
	in.AccessKey = strings.TrimSpace(in.AccessKey)
	if msg := checkStorage(in.Endpoint, in.Region, in.Bucket, in.AccessKey, in.SecretKey); msg != "" {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	cur, err := s.store.GetStorageSettings(r.Context())
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		s.fail(w, err)
		return
	}
	saved := err == nil
	v := store.StorageSettings{Endpoint: in.Endpoint, Region: in.Region, Bucket: in.Bucket, AccessKey: in.AccessKey, SecretEnc: cur.SecretEnc}
	switch {
	case in.SecretKey != "":
		sealed, err := s.box.Seal(in.SecretKey)
		if err != nil {
			s.fail(w, err)
			return
		}
		v.SecretEnc = sealed
	case !saved:
		writeError(w, http.StatusUnprocessableEntity, "Enter the secret key.")
		return
	}
	if err := s.store.SaveStorageSettings(r.Context(), v); err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toStorageDTO(v))
}

// testStorage checks the saved setup against the Space. The reply never has the secret key in it.
func (s *Server) testStorage(w http.ResponseWriter, r *http.Request) {
	cur, err := s.store.GetStorageSettings(r.Context())
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusUnprocessableEntity, "Save the storage settings first.")
		return
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	obj, err := s.objects(r.Context())
	if err != nil {
		// the saved setup cannot be used (for example APP_SECRET changed); the reply says so in plain words
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "message": "The saved storage settings cannot be used. Save them again."})
		return
	}
	if err := obj.Check(r.Context()); err != nil {
		msg := err.Error()
		if plain, err := s.box.Open(cur.SecretEnc); err == nil && plain != "" {
			msg = strings.ReplaceAll(msg, plain, "")
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "message": msg})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "Connected to bucket " + cur.Bucket + "."})
}

// checkStorage returns a message for the first problem with the Space setup, or "". The secret key is checked only when sent.
func checkStorage(endpoint, region, bucket, accessKey, secretKey string) string {
	switch {
	case !validEndpoint(endpoint):
		return "The endpoint must be an https:// address with a host and no path, for example https://sgp1.digitaloceanspaces.com."
	case !regionName.MatchString(region):
		return "The region must be 2 to 20 letters, digits or hyphens."
	case !bucketName.MatchString(bucket):
		return "The bucket must be 3 to 63 characters: lower case letters, digits or hyphens."
	case accessKey == "" || len(accessKey) > 128 || strings.ContainsFunc(accessKey, unicode.IsSpace):
		return "The access key must be 1 to 128 characters with no spaces."
	case len(secretKey) > 256 || strings.ContainsFunc(secretKey, unicode.IsSpace):
		return "The secret key must be 1 to 256 characters with no spaces."
	}
	return ""
}

// validEndpoint is an https address with a host and no path, query or user part.
func validEndpoint(v string) bool {
	u, err := url.Parse(v)
	return err == nil && len(v) <= 255 && u.Scheme == "https" && u.Host != "" && (u.Path == "" || u.Path == "/") &&
		u.RawQuery == "" && u.Fragment == "" && u.User == nil
}

// objects returns the Space client for the saved settings. The client is built again only when the settings
// were saved again, so the secret key is decrypted once per save.
func (s *Server) objects(ctx context.Context) (storage.Objects, error) {
	row, err := s.store.GetStorageSettings(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return nil, storage.ErrNotSet
	}
	if err != nil {
		return nil, err
	}
	s.storageMu.Lock()
	defer s.storageMu.Unlock()
	if s.storageObj != nil && row.UpdatedAt.Equal(s.storageAt) {
		return s.storageObj, nil
	}
	secretKey, err := s.box.Open(row.SecretEnc)
	if err != nil {
		return nil, err
	}
	obj, err := s.newStorage(storage.Settings{
		Endpoint: row.Endpoint, Region: row.Region, Bucket: row.Bucket, AccessKey: row.AccessKey, SecretKey: secretKey,
	})
	if err != nil {
		return nil, err
	}
	s.storageObj, s.storageAt = obj, row.UpdatedAt
	return obj, nil
}

// pictureKey makes the object key: dooh/<client>/<screen>/<16 random hex>.<ext>. The dooh/ prefix keeps these
// objects apart from other apps in the same Space. A new key is made for every upload, so a replaced picture gets a new link.
func pictureKey(clientID, groupID int64, ctype string) (string, error) {
	name, err := randomHex(8)
	if err != nil {
		return "", err
	}
	ext := pictureTypes[ctype]
	if ext == "" {
		ext = videoTypes[ctype]
	}
	return fmt.Sprintf("dooh/%d/%d/%s.%s", clientID, groupID, name, ext), nil
}

// saveContent saves a content row. With a picture (data not nil) the picture goes to the Space first, under a new
// key, and then the row is saved. If the row cannot be saved, the new object is deleted again. It returns the key the
// row had before the change, so the caller can delete that object once the change is committed.
func (s *Server) saveContent(ctx context.Context, c *store.Content, clientID int64, ctype string, data []byte) (string, error) {
	var pic *store.Picture
	if data != nil {
		p, err := s.putPicture(ctx, clientID, c.GroupID, ctype, data, c.PictureKey)
		if err != nil {
			return "", err
		}
		pic = &p
	}
	old, err := s.store.SaveContent(ctx, c, pic)
	if err != nil && pic != nil {
		// dropPicture looks first: if the save did commit and only the reply failed, the key is in use and is kept.
		s.dropPicture(ctx, pic.Key)
	}
	return old, err
}

// putPicture uploads a picture for a group under a new key, and returns where it is kept.
// replacing is the key of the picture this one replaces ("" for none); its size is not counted against the storage limit.
func (s *Server) putPicture(ctx context.Context, clientID, groupID int64, ctype string, data []byte, replacing string) (store.Picture, error) {
	obj, err := s.objects(ctx)
	if err != nil {
		return store.Picture{}, err
	}
	key, err := pictureKey(clientID, groupID, ctype)
	if err != nil {
		return store.Picture{}, err
	}
	// the size is reserved first: a full storage refuses the picture before anything is uploaded
	if err := s.store.ReservePicture(ctx, clientID, key, int64(len(data)), replacing); err != nil {
		return store.Picture{}, err
	}
	if err := obj.Put(ctx, key, ctype, data); err != nil {
		s.log.Error("picture upload failed", "key", key, "error", err)
		s.forgetPicture(ctx, key) // the object is not there, so its record goes
		return store.Picture{}, errUpload
	}
	return store.Picture{Type: ctype, Key: key}, nil
}

// forgetPicture drops the storage record of a picture whose object is gone. The log has the key only.
func (s *Server) forgetPicture(ctx context.Context, key string) {
	if err := s.store.ForgetPicture(context.WithoutCancel(ctx), key); err != nil {
		s.log.Error("picture record delete failed", "key", key, "error", err)
	}
}

// storageFullMessage is what a client sees when a picture does not fit in its storage.
func storageFullMessage(full store.StorageFullError) string {
	return fmt.Sprintf("Storage full: %.2f of %d MB used. Buy more storage to add this picture.",
		float64(full.UsedBytes)/store.BytesPerMB, full.LimitBytes/store.BytesPerMB)
}

// pictureError answers a picture save that failed: storage not set, the upload refused, or anything else.
func (s *Server) pictureError(w http.ResponseWriter, err error) {
	var full store.StorageFullError
	switch {
	case errors.Is(err, storage.ErrNotSet):
		writeError(w, http.StatusServiceUnavailable, storageNotSet)
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "Not found.")
	case errors.As(err, &full):
		writeError(w, http.StatusRequestEntityTooLarge, storageFullMessage(full))
	case errors.Is(err, errUpload):
		writeError(w, http.StatusBadGateway, "The picture could not be saved. Try again.")
	default:
		s.fail(w, err)
	}
}

// dropPicture deletes a picture object that no content uses any more. It runs after the database change is committed.
func (s *Server) dropPicture(ctx context.Context, key string) {
	if key == "" {
		return
	}
	ctx = context.WithoutCancel(ctx) // the delete must finish even if the visitor has gone
	inUse, err := s.store.PictureKeyInUse(ctx, key)
	if err != nil {
		s.log.Error("picture check failed", "key", key, "error", err)
		return
	}
	if !inUse {
		s.removeObject(ctx, key)
	}
}

// removeObject deletes one object from the Space. A failure is logged, not returned: the request has already
// succeeded. The log has the object key only, never a secret or a signed link.
func (s *Server) removeObject(ctx context.Context, key string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second) // finish even if the visitor has gone, but do not hang
	defer cancel()
	obj, err := s.objects(ctx)
	if err != nil {
		s.log.Error("picture delete skipped", "key", key, "error", err)
		return
	}
	if err := obj.Delete(ctx, key); err != nil {
		s.log.Error("picture delete failed", "key", key, "error", err)
		return // the object is still there, so its record stays
	}
	s.forgetPicture(ctx, key)
}

// CountOldPictures records the size of pictures uploaded before storage limits, so the storage of old clients counts.
// It runs once at start-up. With no Space set yet it does nothing; the next start tries again.
func (s *Server) CountOldPictures(ctx context.Context) {
	list, err := s.store.UnrecordedPictures(ctx)
	if err != nil {
		s.log.Error("picture count failed", "error", err)
		return
	}
	if len(list) == 0 {
		return
	}
	obj, err := s.objects(ctx)
	if errors.Is(err, storage.ErrNotSet) {
		return
	}
	if err != nil {
		s.log.Error("picture count skipped", "error", err)
		return
	}
	recorded := 0
	for _, p := range list {
		size, err := obj.Size(ctx, p.Key)
		if errors.Is(err, storage.ErrMissing) {
			size, err = 0, nil // the object is gone: record zero so it is not looked at again
		}
		if err != nil {
			s.log.Error("picture size failed", "key", p.Key, "error", err)
			continue
		}
		if err := s.store.RecordPicture(ctx, p.Key, p.ClientID, size); err != nil {
			s.log.Error("picture record failed", "key", p.Key, "error", err)
			continue
		}
		recorded++
	}
	s.log.Info("old pictures counted", "found", len(list), "recorded", recorded)
}
