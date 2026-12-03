package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/models"
	"github.com/paroquia/agenda-paroquial/internal/repository"
)

type SocialService struct {
	socialRepo *repository.SocialRepository
	eventRepo  *repository.EventRepository
	httpClient *http.Client
}

func NewSocialService(socialRepo *repository.SocialRepository, eventRepo *repository.EventRepository) *SocialService {
	return &SocialService{
		socialRepo: socialRepo,
		eventRepo:  eventRepo,
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
}

// PublishEvent dispatches an event to the selected Meta account (Instagram or Facebook)
func (s *SocialService) PublishEvent(
	ctx context.Context,
	eventID uuid.UUID,
	socialAccountID uuid.UUID,
	userID uuid.UUID,
) (*models.SocialPublication, error) {
	// 1. Verify event status
	event, err := s.eventRepo.GetEventByID(ctx, eventID)
	if err != nil || event == nil {
		return nil, errors.New("evento não encontrado")
	}

	// Rule: Events that require approval must be approved before publication!
	if event.EventTypeRequiresAppr && event.Status != models.EventStatusApproved {
		return nil, errors.New("este evento exige aprovação administrativa e ainda não foi aprovado para publicação nas redes sociais")
	}

	// 2. Fetch social account details
	accounts, err := s.socialRepo.ListAccounts(ctx, "", nil)
	if err != nil {
		return nil, err
	}
	var targetAccount *models.SocialAccount
	for i := range accounts {
		if accounts[i].ID == socialAccountID {
			targetAccount = &accounts[i]
			break
		}
	}
	if targetAccount == nil {
		return nil, errors.New("conta de rede social não encontrada")
	}

	// 3. Prepare payload for Meta Graph API
	caption := fmt.Sprintf("%s\n\n%s\n\nData: %s\nLocal: %s",
		event.Title,
		event.Description,
		event.StartDate.Format("02/01/2006 às 15:04"),
		event.Address,
	)

	pub := &models.SocialPublication{
		ID:                uuid.New(),
		EventID:           event.ID,
		SocialAccountID:   targetAccount.ID,
		Platform:          targetAccount.Platform,
		PublishedByUserID: userID,
	}

	// Call Meta API (or simulate cleanly if using demo tokens)
	postID, postURL, pubErr := s.callMetaGraphAPI(ctx, targetAccount, caption, event.MainPosterURL)

	now := time.Now()
	pub.PublishedAt = &now

	if pubErr != nil {
		pub.Status = "failed"
		pub.ErrorMessage = pubErr.Error()
	} else {
		pub.Status = "published"
		pub.PostID = postID
		pub.PostURL = postURL
	}

	// 4. Save record in database
	_ = s.socialRepo.RecordPublication(ctx, pub)

	if pubErr != nil {
		return pub, pubErr
	}
	return pub, nil
}

func (s *SocialService) callMetaGraphAPI(
	ctx context.Context,
	account *models.SocialAccount,
	message string,
	imageURL string,
) (postID, postURL string, err error) {
	if account.AccessToken == "" || account.AccessToken == "mock_token" {
		return "", "", errors.New("credencial da Meta indisponível")
	}
	if account.Platform != "facebook" {
		return "", "", errors.New("publicação do Instagram exige o fluxo de criação e publicação de mídia")
	}

	// Production call to Meta Graph API v19.0
	var endpoint string
	payload := make(map[string]interface{})

	if account.Platform == "facebook" {
		endpoint = fmt.Sprintf("https://graph.facebook.com/v19.0/%s/feed", account.PageIDOrIGID)
		payload["message"] = message
		if imageURL != "" {
			payload["link"] = imageURL
		}
		payload["access_token"] = account.AccessToken

	}

	bodyBytes, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("falha na conexão com API da Meta: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", "", fmt.Errorf("erro retornado pela Meta API (%d)", resp.StatusCode)
	}

	var resData struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(respBody, &resData) != nil || resData.ID == "" {
		return "", "", errors.New("resposta inválida da Meta API")
	}

	postURL = fmt.Sprintf("https://www.%s.com/p/%s", account.Platform, resData.ID)
	return resData.ID, postURL, nil
}
