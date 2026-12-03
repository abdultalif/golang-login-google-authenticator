package totp

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"time"

	"github.com/pquerna/otp"
	pqtotp "github.com/pquerna/otp/totp"
)

type Key struct {
	Secret   string
	URL      string
	QRBase64 string
}

// Google Authenticator memakai SHA1, 6 digit, periode 30 detik.
func Generate(issuer, account string) (*Key, error) {
	k, err := pqtotp.Generate(pqtotp.GenerateOpts{
		Issuer:      issuer,
		AccountName: account,
		Period:      30,
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA1,
	})
	if err != nil {
		return nil, err
	}
	img, err := k.Image(256, 256)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return &Key{
		Secret:   k.Secret(),
		URL:      k.URL(),
		QRBase64: "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()),
	}, nil
}

// Validate menerima toleransi ±1 periode (30 detik) untuk selisih jam.
func Validate(code, secret string) bool {
	ok, err := pqtotp.ValidateCustom(code, secret, time.Now(), pqtotp.ValidateOpts{
		Period:    30,
		Skew:      1,
		Digits:    otp.DigitsSix,
		Algorithm: otp.AlgorithmSHA1,
	})
	return err == nil && ok
}
