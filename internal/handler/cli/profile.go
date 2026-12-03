package cli

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/tuanta7/engo/pkg/aesgcm"
	"github.com/tuanta7/engo/pkg/diskwrite"
	"golang.org/x/crypto/argon2"
)

type Profile struct {
	Salt      []byte `json:"salt"`
	APIKey    []byte `json:"api_key"`
	APISecret []byte `json:"api_secret"`
}

type ProfileHandler struct {
}

func NewProfileHandler() ProfileHandler {
	return ProfileHandler{}
}

func (p *ProfileHandler) LoadCredentials(password string) (apiKey, apiSecret []byte, err error) {
	if password == "" {
		return nil, nil, fmt.Errorf("password must not be empty")
	}

	profilePath, err := profilePath()
	if err != nil {
		return nil, nil, err
	}

	data, err := os.ReadFile(profilePath)
	if err != nil {
		return nil, nil, err
	}

	var profile Profile
	if err := json.Unmarshal(data, &profile); err != nil {
		return nil, nil, fmt.Errorf("invalid credentials file: %w", err)
	}

	return decryptProfile(&profile, []byte(password))
}

func (p *ProfileHandler) SaveCredentials(apiKey, apiSecret, password string) error {
	if password == "" {
		return fmt.Errorf("password must not be empty")
	}

	profilePath, err := profilePath()
	if err != nil {
		return err
	}

	profile, err := encryptProfile([]byte(apiKey), []byte(apiSecret), []byte(password))
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(profile, "", "\t")
	if err != nil {
		return err
	}

	return diskwrite.AtomicRename(profilePath, data, 0600)
}

func profilePath() (string, error) {
	userConfigDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	dir := filepath.Join(userConfigDir, "engocli")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}

	return filepath.Join(dir, "profile.json"), nil
}

func encryptProfile(apiKey, apiSecret, password []byte) (*Profile, error) {
	salt := make([]byte, 16)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, err
	}

	cipher, err := aesgcm.New(deriveKey(password, salt))
	if err != nil {
		return nil, err
	}

	encryptedAPIKey, err := cipher.Encrypt(apiKey)
	if err != nil {
		return nil, err
	}

	encryptedAPISecret, err := cipher.Encrypt(apiSecret)
	if err != nil {
		return nil, err
	}

	return &Profile{
		Salt:      salt,
		APIKey:    encryptedAPIKey,
		APISecret: encryptedAPISecret,
	}, nil
}

func decryptProfile(p *Profile, password []byte) (apiKey, apiSecret []byte, err error) {
	cipher, err := aesgcm.New(deriveKey(password, p.Salt))
	if err != nil {
		return nil, nil, err
	}

	apiKey, err = cipher.Decrypt(p.APIKey)
	if err != nil {
		return nil, nil, fmt.Errorf("decrypt API key: %w", err)
	}

	apiSecret, err = cipher.Decrypt(p.APISecret)
	if err != nil {
		return nil, nil, fmt.Errorf("decrypt API secret: %w", err)
	}

	return apiKey, apiSecret, nil
}

func deriveKey(password, salt []byte) []byte {
	// Argon2id: 19 MiB memory, 2 passes, 1 thread, 32-byte key.
	return argon2.IDKey(password, salt, 2, 19*1024, 1, 32)
}
