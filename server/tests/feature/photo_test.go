package feature_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"app/domain/chat"
	"app/domain/photo"
	"app/models"
	"app/realtime"
	"app/tests"
)

func pngBytes(t *testing.T, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := range 64 {
		for x := range 64 {
			if (x+y)%4 == 0 {
				img.SetRGBA(x, y, c)
			} else {
				img.SetRGBA(x, y, color.RGBA{240, 240, 240, 255})
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestPhotoSymmetryLevelBlurAndGoogleSignIn(t *testing.T) {
	ctx := tests.New(t).Context()
	people := models.NewContacts(ctx)
	whoA, _ := people.Who("dev-a")
	whoB, _ := people.Who("dev-b")
	cid := people.Save(
		realtime.Saving{Device: "dev-a", Country: "ID"},
		realtime.Saving{Device: "dev-b", Country: "ID"},
		chat.SavedTurns{Count: 12, Started: true}, // Lv 2
	)

	vA, err := photo.Process(pngBytes(t, color.RGBA{220, 40, 60, 255}))
	if err != nil {
		t.Fatal(err)
	}
	vB, err := photo.Process(pngBytes(t, color.RGBA{20, 150, 220, 255}))
	if err != nil {
		t.Fatal(err)
	}

	// Only Alice has uploaded: strictly blocked on both sides.
	if err := models.PutPhoto(ctx, whoA, vA); err != nil {
		t.Fatal(err)
	}
	if _, ok := models.ContactPhoto(ctx, whoA, cid); ok {
		t.Fatalf("alice saw bob's photo when bob had none")
	}
	if _, ok := models.ContactPhoto(ctx, whoB, cid); ok {
		t.Fatalf("bob saw alice's photo without uploading his own")
	}

	// Both upload: each receives the Lv 2 blurred JPEG, never the Lv 4 sharp JPEG.
	if err := models.PutPhoto(ctx, whoB, vB); err != nil {
		t.Fatal(err)
	}
	gotA, ok := models.ContactPhoto(ctx, whoA, cid)
	if !ok || !bytes.Equal(gotA, vB.Lv2) || bytes.Equal(gotA, vB.Sharp) {
		t.Fatalf("alice expected bob's Lv 2 blurred bytes (ok=%v)", ok)
	}
	gotB, ok := models.ContactPhoto(ctx, whoB, cid)
	if !ok || !bytes.Equal(gotB, vA.Lv2) || bytes.Equal(gotB, vA.Sharp) {
		t.Fatalf("bob expected alice's Lv 2 blurred bytes (ok=%v)", ok)
	}

	// Google sign-in migrates Alice's photo to her Google account.
	if err := models.SignIn(ctx, "dev-a", "google-sub-123"); err != nil {
		t.Fatal(err)
	}
	gA, signed := people.Who("dev-a")
	if !signed || !models.HasPhoto(ctx, gA) {
		t.Fatalf("photo did not move to Google account (signed=%v)", signed)
	}

	// Deleting removes symmetric visibility immediately.
	if err := models.DeletePhoto(ctx, gA); err != nil {
		t.Fatal(err)
	}
	if _, ok := models.ContactPhoto(ctx, whoB, cid); ok {
		t.Fatalf("bob still saw alice's photo after deletion")
	}
}
