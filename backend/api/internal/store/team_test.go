package store

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// teamEmail makes an email nobody else uses, so tests can share one database.
func teamEmail(prefix string) string {
	return fmt.Sprintf("%s-%d@example.com", prefix, time.Now().UnixNano())
}

// TestTeamGuards: nobody changes their own sign-in, the last owner cannot be demoted or removed, and a sign-in that is
// not in the team is not found. The console's password reset changes only the owner's sign-in.
func TestTeamGuards(t *testing.T) {
	st := openTest(t)
	ctx := context.Background()
	ownerEmail := teamEmail("team-owner")
	clientID, err := st.CreateClient(ctx, "Team guards", ownerEmail, "hash")
	if err != nil {
		t.Fatal(err)
	}
	owner, err := st.UserByEmail(ctx, ownerEmail)
	if err != nil {
		t.Fatal(err)
	}
	editorID, err := st.AddMember(ctx, clientID, teamEmail("team-editor"), "hash", RoleEditor)
	if err != nil {
		t.Fatal(err)
	}

	if err := st.SetMemberRole(ctx, clientID, owner.ID, owner.ID, RoleEditor); !errors.Is(err, ErrOwnSignIn) {
		t.Fatalf("owner demotes own sign-in: %v, want ErrOwnSignIn", err)
	}
	if err := st.RemoveMember(ctx, clientID, owner.ID, owner.ID); !errors.Is(err, ErrOwnSignIn) {
		t.Fatalf("owner removes own sign-in: %v, want ErrOwnSignIn", err)
	}
	if err := st.SetMemberRole(ctx, clientID, owner.ID, 987654321, RoleViewer); !errors.Is(err, ErrNotFound) {
		t.Fatalf("change a sign-in outside the team: %v, want ErrNotFound", err)
	}
	if err := st.ResetMemberPassword(ctx, clientID, owner.ID, 987654321, "hash"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("reset a sign-in outside the team: %v, want ErrNotFound", err)
	}

	// a second owner may demote the first; then the remaining owner is the last one and is protected
	if err := st.SetMemberRole(ctx, clientID, owner.ID, editorID, RoleOwner); err != nil {
		t.Fatalf("promote editor to owner: %v", err)
	}
	if err := st.SetMemberRole(ctx, clientID, editorID, owner.ID, RoleViewer); err != nil {
		t.Fatalf("second owner demotes the first: %v", err)
	}
	if err := st.SetMemberRole(ctx, clientID, owner.ID, editorID, RoleViewer); !errors.Is(err, ErrLastOwner) {
		t.Fatalf("demote the last owner: %v, want ErrLastOwner", err)
	}
	if err := st.RemoveMember(ctx, clientID, owner.ID, editorID); !errors.Is(err, ErrLastOwner) {
		t.Fatalf("remove the last owner: %v, want ErrLastOwner", err)
	}

	// owners first in the list
	members, err := st.ClientMembers(ctx, clientID)
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != 2 || members[0].ID != editorID || members[0].Role != RoleOwner || members[1].Role != RoleViewer {
		t.Fatalf("members %+v, want the owner first, then the viewer", members)
	}

	// the console's reset changes the owner's sign-in only: the sign-in with the owner role is editorID now
	newOwnerEmail := teamEmail("team-new-owner")
	if err := st.SetClientLogin(ctx, clientID, newOwnerEmail, "hash2"); err != nil {
		t.Fatal(err)
	}
	gotEditor, err := st.UserByID(ctx, editorID)
	if err != nil {
		t.Fatal(err)
	}
	gotOld, err := st.UserByID(ctx, owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotEditor.Email != newOwnerEmail || gotOld.Email != ownerEmail {
		t.Fatalf("console reset: owner row email %q, viewer row email %q; want the owner row changed only", gotEditor.Email, gotOld.Email)
	}

	// the client list shows the client once, with the owner's email, although it has two sign-ins
	clients, err := st.ListClients(ctx)
	if err != nil {
		t.Fatal(err)
	}
	rows := 0
	for _, c := range clients {
		if c.ID == clientID {
			rows++
			if c.Email != newOwnerEmail {
				t.Fatalf("client list email %q, want the owner's %q", c.Email, newOwnerEmail)
			}
		}
	}
	if rows != 1 {
		t.Fatalf("client listed %d times, want 1", rows)
	}
}

// TestTeamAddAndCap: an email in use is refused, and a team holds at most maxTeam sign-ins.
func TestTeamAddAndCap(t *testing.T) {
	st := openTest(t)
	ctx := context.Background()
	ownerEmail := teamEmail("team-cap-owner")
	clientID, err := st.CreateClient(ctx, "Team cap", ownerEmail, "hash")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddMember(ctx, clientID, ownerEmail, "hash", RoleViewer); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("add with an email in use: %v, want ErrEmailTaken", err)
	}
	for i := 1; i < maxTeam; i++ {
		if _, err := st.AddMember(ctx, clientID, teamEmail(fmt.Sprintf("team-cap-%d", i)), "hash", RoleViewer); err != nil {
			t.Fatalf("member %d: %v", i, err)
		}
	}
	if _, err := st.AddMember(ctx, clientID, teamEmail("team-cap-over"), "hash", RoleViewer); !errors.Is(err, ErrTeamFull) {
		t.Fatalf("member over the cap: %v, want ErrTeamFull", err)
	}
	members, err := st.ClientMembers(ctx, clientID)
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != maxTeam {
		t.Fatalf("%d members, want %d", len(members), maxTeam)
	}
}
