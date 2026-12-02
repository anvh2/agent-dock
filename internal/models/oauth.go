package models

import "time"

type OAuthSession struct {
 RefreshHash, AccessHash [32]byte
 ClientID, ID string
 AccessExpiry, Expires time.Time
}

type OAuthClient struct {
 ID string `json:"client_id"`
 RedirectURIs []string `json:"redirect_uris"`
}

