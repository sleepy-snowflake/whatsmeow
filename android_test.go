// Copyright (c) 2026 Tulir Asokan
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package whatsmeow

import (
	"testing"

	"go.mau.fi/whatsmeow/proto/waWa6"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/util/keys"
)

func newTestDevice() *store.Device {
	identityKey := keys.NewKeyPair()
	return &store.Device{
		RegistrationID: 1234,
		IdentityKey:    identityKey,
		SignedPreKey:   identityKey.CreateSignedPreKey(1),
	}
}

func TestSetAndroidLoginAppliesOnlyAfterLinking(t *testing.T) {
	device := newTestDevice()
	cli := &Client{Store: device}
	cli.SetAndroidLogin()

	registration := cli.GetClientPayload()
	if got := registration.GetUserAgent().GetPlatform(); got != waWa6.ClientPayload_UserAgent_WEB {
		t.Fatalf("registration platform = %v, want WEB", got)
	}
	if registration.GetWebInfo() == nil {
		t.Fatal("registration payload lost WebInfo")
	}
	if got := registration.GetUserAgent().GetDevice(); got != "Desktop" {
		t.Fatalf("registration device = %q, want Desktop", got)
	}

	jid := types.NewJID("1234567890", types.DefaultUserServer)
	device.ID = &jid
	login := cli.GetClientPayload()
	if got := login.GetUserAgent().GetPlatform(); got != waWa6.ClientPayload_UserAgent_ANDROID {
		t.Fatalf("login platform = %v, want ANDROID", got)
	}
	if login.GetWebInfo() != nil {
		t.Fatalf("login WebInfo = %v, want nil", login.GetWebInfo())
	}
	ua := login.GetUserAgent()
	if got := ua.GetDevice(); got != "Pixel 9" {
		t.Fatalf("login device = %q, want Pixel 9", got)
	}
	if got := ua.GetManufacturer(); got != "Google" {
		t.Fatalf("login manufacturer = %q, want Google", got)
	}
	if got := ua.GetOsVersion(); got != "16" {
		t.Fatalf("login OS version = %q, want 16", got)
	}
	if got := ua.GetOsBuildNumber(); got != "BP2A.250605.031.A2" {
		t.Fatalf("login OS build number = %q, want BP2A.250605.031.A2", got)
	}
}

func TestSetAndroidLoginDoesNotMutateStoreDefaults(t *testing.T) {
	jid := types.NewJID("1234567890", types.DefaultUserServer)
	cli := &Client{Store: &store.Device{
		ID:          &jid,
		IdentityKey: keys.NewKeyPair(),
	}}
	cli.SetAndroidLogin()
	_ = cli.GetClientPayload()

	if got := store.BaseClientPayload.GetUserAgent().GetPlatform(); got != waWa6.ClientPayload_UserAgent_WEB {
		t.Fatalf("BaseClientPayload platform = %v, want WEB", got)
	}
	if store.BaseClientPayload.GetWebInfo() == nil {
		t.Fatal("BaseClientPayload lost WebInfo")
	}
	if got := store.BaseClientPayload.GetUserAgent().GetDevice(); got != "Desktop" {
		t.Fatalf("BaseClientPayload device = %q, want Desktop", got)
	}
}
