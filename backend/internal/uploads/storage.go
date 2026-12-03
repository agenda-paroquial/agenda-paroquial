package uploads

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

const MaxSize = 4 << 20

type UploadService struct {
	directory string
	endpoint  string
	publicKey string
	client    *http.Client
}

func NewUploadService(directory, supabaseURL, publicKey string) *UploadService {
	return &UploadService{
		directory: directory,
		endpoint:  strings.TrimRight(supabaseURL, "/"),
		publicKey: publicKey,
		client:    &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}
}

func (s *UploadService) SaveFile(ctx context.Context, header *multipart.FileHeader, authorization string) (string, string, int64, error) {
	if header.Size <= 0 || header.Size > MaxSize {
		return "", "", 0, errors.New("imagem deve ter até 4 MB")
	}
	file, err := header.Open()
	if err != nil {
		return "", "", 0, errors.New("não foi possível abrir o arquivo")
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, MaxSize+1))
	if err != nil || len(data) > MaxSize {
		return "", "", 0, errors.New("arquivo inválido")
	}
	mimeType := http.DetectContentType(data)
	switch mimeType {
	case "image/jpeg", "image/png", "image/gif", "image/webp":
	default:
		return "", "", 0, errors.New("formato de imagem inválido")
	}
	name := uuid.NewString()
	if s.endpoint == "" {
		if err = os.MkdirAll(s.directory, 0700); err == nil {
			err = os.WriteFile(filepath.Join(s.directory, name), data, 0600)
		}
	} else {
		var body io.ReadCloser
		body, err = s.request(ctx, http.MethodPost, "/object/agenda-images/"+name, mimeType, bytes.NewReader(data), authorization)
		if err == nil {
			body.Close()
		}
	}
	if err != nil {
		return "", "", 0, errors.New("armazenamento indisponível")
	}
	return name, mimeType, int64(len(data)), nil
}

func (s *UploadService) Open(ctx context.Context, name, authorization string) (io.ReadCloser, error) {
	if _, err := uuid.Parse(name); err != nil {
		return nil, err
	}
	if s.endpoint == "" {
		return os.Open(filepath.Join(s.directory, name))
	}
	return s.request(ctx, http.MethodGet, "/object/authenticated/agenda-images/"+name, "", nil, authorization)
}

func (s *UploadService) Delete(ctx context.Context, name, authorization string) error {
	if _, err := uuid.Parse(name); err != nil {
		return err
	}
	if s.endpoint == "" {
		err := os.Remove(filepath.Join(s.directory, name))
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	body, err := s.request(ctx, http.MethodDelete, "/object/agenda-images/"+name, "", nil, authorization)
	if err != nil {
		return err
	}
	return body.Close()
}

func (s *UploadService) request(ctx context.Context, method, path, contentType string, body io.Reader, authorization string) (io.ReadCloser, error) {
	if s.publicKey == "" || authorization == "" {
		return nil, errors.New("armazenamento sem credencial")
	}
	req, err := http.NewRequestWithContext(ctx, method, s.endpoint+"/storage/v1"+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("apikey", s.publicKey)
	req.Header.Set("Authorization", authorization)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	res, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode/100 != 2 {
		res.Body.Close()
		if res.StatusCode == http.StatusNotFound && method == http.MethodDelete {
			return io.NopCloser(strings.NewReader("")), nil
		}
		return nil, errors.New("operação de armazenamento recusada")
	}
	return res.Body, nil
}
