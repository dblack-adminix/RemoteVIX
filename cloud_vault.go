package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"golang.org/x/crypto/argon2"
)

const vaultHeader = "RemoteVIX-vault-v1\n"
const vaultLimit = 32 << 20

func vaultAEAD(pass string, salt []byte) (cipher.AEAD, error) {
	key := argon2.IDKey([]byte(pass), salt, 3, 64*1024, 2, 32)
	defer clear(key)
	block, e := aes.NewCipher(key)
	if e != nil {
		return nil, e
	}
	return cipher.NewGCM(block)
}
func sealVault(data []byte, pass string) ([]byte, error) {
	if pass == "" {
		return nil, errors.New("Введите пароль шифрования каталога")
	}
	salt := make([]byte, 16)
	if _, e := rand.Read(salt); e != nil {
		return nil, e
	}
	a, e := vaultAEAD(pass, salt)
	if e != nil {
		return nil, e
	}
	nonce := make([]byte, a.NonceSize())
	if _, e = rand.Read(nonce); e != nil {
		return nil, e
	}
	head := append([]byte(vaultHeader), salt...)
	head = append(head, nonce...)
	return a.Seal(head, nonce, data, head), nil
}
func openVault(data []byte, pass string) ([]byte, error) {
	start := len(vaultHeader)
	end := start + 16 + 12
	if len(data) < end+16 || len(data) > vaultLimit || !bytes.HasPrefix(data, []byte(vaultHeader)) {
		return nil, errors.New("Неверный формат облачного каталога RemoteVIX")
	}
	a, e := vaultAEAD(pass, data[start:start+16])
	if e != nil {
		return nil, e
	}
	plain, e := a.Open(nil, data[start+16:end], data[end:], data[:end])
	if e != nil {
		return nil, errors.New("Не удалось открыть каталог: проверьте пароль шифрования и целостность файла")
	}
	return plain, nil
}
