// Copyright (c) 2026 Tulir Asokan
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package whatsmeow

import (
	"google.golang.org/protobuf/proto"

	"go.mau.fi/whatsmeow/proto/waWa6"
)

// SetAndroidLogin makes the client present itself as an Android phone
// companion when connecting an already linked device, so the server sends
// phone-only content such as view-once media.
//
// Linking keeps the default web identity: claiming Android during
// registration can break pairing. The change is confined to the client's
// login payload and does not mutate the package-level store defaults.
func (cli *Client) SetAndroidLogin() {
	cli.GetClientPayload = func() *waWa6.ClientPayload {
		payload := cli.Store.GetClientPayload()
		if cli.Store.ID != nil {
			payload.UserAgent.Platform = waWa6.ClientPayload_UserAgent_ANDROID.Enum()
			payload.UserAgent.Device = proto.String("Pixel 9")
			payload.UserAgent.Manufacturer = proto.String("Google")
			payload.UserAgent.OsVersion = proto.String("16")
			payload.UserAgent.OsBuildNumber = proto.String("BP2A.250605.031.A2")
			payload.WebInfo = nil
		}
		return payload
	}
}
