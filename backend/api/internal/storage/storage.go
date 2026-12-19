// Package storage keeps promo pictures in a DigitalOcean Space (S3 compatible), through the minio client.
// The bucket is private: players get short signed links, never a public address.
package storage

import (
	"bytes"
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// ErrNotSet means no storage settings are saved yet.
var ErrNotSet = errors.New("picture storage is not set up")

// ErrMissing means the object is not in the Space.
var ErrMissing = errors.New("picture object not found")

// Objects is the part of the Space that the server uses.
type Objects interface {
	Put(ctx context.Context, key, contentType string, data []byte) error
	Delete(ctx context.Context, key string) error
	SignedURL(ctx context.Context, key string) (string, error)
	Check(ctx context.Context) error
	// Size returns the size of an object in bytes. It returns ErrMissing when the object is not there.
	Size(ctx context.Context, key string) (int64, error)
}

// Settings are the saved Space details. SecretKey is the plain secret, kept in memory only.
type Settings struct {
	Endpoint  string // https address, for example https://sgp1.digitaloceanspaces.com
	Region    string
	Bucket    string
	AccessKey string
	SecretKey string
}

// signedURLTTL is how long a picture link works. The player asks again for each picture.
const signedURLTTL = 5 * time.Minute

type space struct {
	c      *minio.Client
	bucket string
}

// New makes a client for the Space. It does not connect; Check does that.
func New(s Settings) (Objects, error) {
	u, err := url.Parse(s.Endpoint)
	if err != nil {
		return nil, err
	}
	c, err := minio.New(u.Host, &minio.Options{
		Creds:  credentials.NewStaticV4(s.AccessKey, s.SecretKey, ""),
		Secure: true,
		Region: s.Region,
	})
	if err != nil {
		return nil, err
	}
	return &space{c: c, bucket: s.Bucket}, nil
}

func (s *space) Put(ctx context.Context, key, contentType string, data []byte) error {
	_, err := s.c.PutObject(ctx, s.bucket, key, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{ContentType: contentType})
	return err
}

func (s *space) Delete(ctx context.Context, key string) error {
	return s.c.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{})
}

func (s *space) Size(ctx context.Context, key string) (int64, error) {
	info, err := s.c.StatObject(ctx, s.bucket, key, minio.StatObjectOptions{})
	if minio.ToErrorResponse(err).Code == "NoSuchKey" {
		return 0, ErrMissing
	}
	if err != nil {
		return 0, err
	}
	return info.Size, nil
}

func (s *space) SignedURL(ctx context.Context, key string) (string, error) {
	u, err := s.c.PresignedGetObject(ctx, s.bucket, key, signedURLTTL, nil)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

// Check asks the Space whether the bucket exists and the keys work. Only the Space's own short reason is kept,
// so no key or address is passed back in a message.
func (s *space) Check(ctx context.Context) error {
	ok, err := s.c.BucketExists(ctx, s.bucket)
	if err != nil {
		if r := minio.ToErrorResponse(err); r.Message != "" {
			return errors.New(r.Message)
		}
		return errors.New("Could not reach the Space. Check the endpoint and region.")
	}
	if !ok {
		return errors.New("The bucket was not found.")
	}
	return nil
}
