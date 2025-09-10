package helpers

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"gopkg.in/oauth2.v3"
	"gopkg.in/oauth2.v3/errors"
	"gopkg.in/oauth2.v3/manage"
	"gopkg.in/oauth2.v3/models"
	"gopkg.in/oauth2.v3/server"

	"github.com/infradigitaledukasi/ms_maja_usk/config"
)

var Srv *server.Server
var ClientStore *PostgreSQLClientStore
var Oauth2Manager *manage.Manager

type PostgreSQLClientStore struct {
	DB *sql.DB
}

type PostgreSQLTokenStore struct {
	DB *sql.DB
}

func (cs *PostgreSQLClientStore) Create(client oauth2.ClientInfo) error {
	query := "INSERT INTO oauth_clients (client_id, client_secret) VALUES ($1, $2)"
	_, err := cs.DB.Exec(query, client.GetID(), client.GetSecret())
	return err
}

func (cs *PostgreSQLClientStore) GetByID(id string) (oauth2.ClientInfo, error) {
	var clientInfo models.Client
	query := "SELECT client_id, client_secret FROM oauth_clients WHERE client_id = $1"
	err := cs.DB.QueryRow(query, id).Scan(&clientInfo.ID, &clientInfo.Secret)
	if err != nil {
		return nil, err
	}
	return &clientInfo, nil
}

func (s *PostgreSQLTokenStore) Create(info oauth2.TokenInfo) error {
	var currentTime = time.Now().UTC()

	// Determine expiration times
	accessTokenExp := currentTime.Add(info.GetAccessExpiresIn())

	clientID := info.GetClientID()

	clientInfo, err := ClientStore.GetByID(clientID)
	if err != nil {
		return err
	}
	clientSecret := clientInfo.GetSecret()

	query := `
        INSERT INTO oauth_tokens
        (access_token, client_id, token_type, expired_timestamp, expires_in, client_secret, scope)
        VALUES ($1, $2, $3, $4, $5, $6, $7)
    `
	_, err = s.DB.Exec(query, info.GetAccess(), info.GetClientID(), "Bearer", accessTokenExp, int(info.GetAccessExpiresIn().Seconds()), clientSecret, "all")
	return err
}

func (s *PostgreSQLTokenStore) RemoveByCode(code string) error {
	_, err := s.DB.Exec("DELETE FROM oauth_tokens WHERE id = $1", code)
	return err
}

func (s *PostgreSQLTokenStore) RemoveByAccess(access string) error {
	_, err := s.DB.Exec("DELETE FROM oauth_tokens WHERE access_token = $1", access)
	return err
}

func (s *PostgreSQLTokenStore) RemoveByRefresh(refresh string) error {
	_, err := s.DB.Exec("DELETE FROM oauth_tokens WHERE refresh_token = $1", refresh)
	return err
}

func (s *PostgreSQLTokenStore) GetByCode(code string) (oauth2.TokenInfo, error) {
	return s.getTokenInfo("SELECT access_token, refresh_token, client_id, user_id, scope, token_type, expired_timestamp, expires_in FROM oauth_tokens WHERE id = $1", code)
}

func (s *PostgreSQLTokenStore) GetByAccess(access string) (oauth2.TokenInfo, error) {
	var clientID string
	var accessToken string
	var expiredTimestamp time.Time
	currentTime := time.Now().UTC()

	err := s.DB.QueryRow("SELECT client_id, access_token, expired_timestamp FROM oauth_tokens WHERE access_token = $1", access).
		Scan(&clientID, &accessToken, &expiredTimestamp)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.ErrInvalidAccessToken
		}
		return nil, err
	}

	if currentTime.After(expiredTimestamp) {
		return nil, errors.ErrInvalidAccessToken
	}

	token := &models.Token{
		Access:   accessToken,
		ClientID: clientID,
	}

	return token, nil
}

func (s *PostgreSQLTokenStore) GetByRefresh(refresh string) (oauth2.TokenInfo, error) {
	var accessToken string
	var refreshToken string
	var clientID string
	var refreshExpiredTimestamp time.Time
	currentTime := time.Now().UTC()

	err := s.DB.QueryRow("SELECT access_token, refresh_token, client_id, refresh_expired_timestamp FROM oauth_tokens WHERE refresh_token = $1", refresh).
		Scan(&accessToken, &refreshToken, &clientID, &refreshExpiredTimestamp)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.ErrInvalidRefreshToken
		}
		return nil, err
	}

	if currentTime.After(refreshExpiredTimestamp) {
		return nil, errors.ErrInvalidRefreshToken
	}

	token := &models.Token{
		Access:   accessToken,
		Refresh:  refreshToken,
		ClientID: clientID,
	}

	return token, nil
}

func (s *PostgreSQLTokenStore) getTokenInfo(query, param string) (oauth2.TokenInfo, error) {
	var data []byte
	err := s.DB.QueryRow(query, param).Scan(&data)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.ErrInvalidAccessToken
		}
		return nil, err
	}

	token := &models.Token{
		UserID: string(data),
	}

	return token, nil
}

func OauthSetup() {
	manager := manage.NewDefaultManager()

	// Setup client credentials token configuration
	clientCredCfg := &manage.Config{
		AccessTokenExp:    time.Hour * 2,
		IsGenerateRefresh: false,
	}
	manager.SetClientTokenCfg(clientCredCfg)

	sqlDB, err := config.GormDB.DB()
	if err != nil {
		log.Fatalf("Failed to get SQL DB from GORM: %v", err)
	}

	// Initialize OAuth2 server
	tokenStore := &PostgreSQLTokenStore{DB: sqlDB}
	manager.MapTokenStorage(tokenStore)

	clientStore := &PostgreSQLClientStore{DB: sqlDB}
	manager.MapClientStorage(clientStore)

	srv := server.NewDefaultServer(manager)
	srv.SetAllowGetAccessRequest(true)

	// Set client info handler
	srv.SetClientInfoHandler(server.ClientFormHandler)

	// Error handling
	srv.SetInternalErrorHandler(func(err error) (re *errors.Response) {
		log.Println("Internal Error:", err.Error())
		return
	})

	srv.SetResponseErrorHandler(func(re *errors.Response) {
		log.Println("Response Error:", re.Error.Error())
	})

	Srv = srv
	ClientStore = clientStore
	Oauth2Manager = manager
}

func GetClientIDFromToken(tokenString string) (string, error) {
	tokenInfo, err := Srv.Manager.LoadAccessToken(tokenString)
	if err != nil {
		fmt.Println("❌ Gagal memuat token:", err) // Tambahkan log error
		return "", err
	}

	clientID := tokenInfo.GetClientID()
	if clientID == "" {
		fmt.Println("⚠️ Client ID tidak ditemukan dalam token") // Tambahkan log
		return "", fmt.Errorf("Client ID not found in token")
	}

	return clientID, nil
}
