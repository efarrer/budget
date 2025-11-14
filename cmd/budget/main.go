package main

import (
	"budget/serializer"
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"io/ioutil"
	"log"
	"maps"
	"math"
	"net/http"
	"os"
	"path"
	"sync"
	"time"

	"github.com/gocarina/gocsv"
	"github.com/google/uuid"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
)

var (
	googleOauthConfig *oauth2.Config
)

//go:embed html
var embeddedFS embed.FS

// A mutex is used to ensure thread-safe access to the JSON files
var mu sync.Mutex

var dbPath string

// Budget data structures
type Payday struct {
	Name     string `json:"name"`
	Accounts []struct {
		Name   string  `json:"name"`
		Amount float64 `json:"amount"`
	} `json:"accounts"`
	Envelopes map[string]float64 `json:"envelopes"`
}

type PaydayConfig struct {
	Paydays []Payday `json:"paydays"`
}

type BudgetData struct {
	Accounts  map[string]float64 `json:"accounts"`
	Envelopes map[string]float64 `json:"envelopes"`
}

type Ordering struct {
	EnvelopeOrder []string `json:"envelopeOrder"`
	AccountOrder  []string `json:"accountOrder"`
}

type Token struct {
	// Fields taken from oath2.Token
	AccessToken  string    `json:"access_token,omitempty"`
	TokenType    string    `json:"token_type,omitempty"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	Expiry       time.Time `json:"expiry,omitempty"`
}

type GeneralConfig struct {
	Name                    string `json:"name"`
	GoogleDriveClientID     string `json:"google_drive_client_id"`
	GoogleDriveClientSecret string `json:"google_drive_client_secret"`
	GoogleDrivePath         string `json:"google_drive_path"`
	HostRootURL             string `json:"host_root_url"`
	Token                   Token  `json:"token"`
}

type AllConfigs struct {
	General  GeneralConfig `json:"general"`
	Ordering Ordering      `json:"ordering"`
	Payday   PaydayConfig  `json:"payday"`
}

func (bd BudgetData) Clone() BudgetData {
	return BudgetData{
		Accounts:  maps.Clone(bd.Accounts),
		Envelopes: maps.Clone(bd.Envelopes),
	}
}

type Transaction struct {
	ID            string  `json:"id"`
	Date          string  `json:"date"`
	Type          string  `json:"type"` // "Payday", "Transfer", "Spending"
	Amount        float64 `json:"amount"`
	SourceAccount string  `json:"sourceAccount,omitempty"`
	DestAccount   string  `json:"destAccount,omitempty"`
	Envelope      string  `json:"envelope,omitempty"`
	Description   string  `json:"description,omitempty"`
	Notes         string  `json:"notes,omitempty"`
	// For "Payday" transactions, a breakdown of deposits
	PaydayDeposits map[string]float64 `json:"paydayDeposits,omitempty"`
	Accounts       map[string]float64 `json:"accounts"`
	Envelopes      map[string]float64 `json:"envelopes"`
}

// Middleware
func withMethod(method string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			http.Error(w, fmt.Sprintf("Only %s method is supported", method), http.StatusMethodNotAllowed)
			return
		}
		next(w, r)
	}
}

func withLock(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		next(w, r)
	}
}

type Database struct {
	budget       *serializer.Serializer[BudgetData]
	config       *serializer.Serializer[PaydayConfig]
	ordering     *serializer.Serializer[Ordering]
	transactions *serializer.Serializer[[]Transaction]
	general      *serializer.Serializer[GeneralConfig]
}

func readGeneralConfig() *serializer.Serializer[GeneralConfig] {
	generalConfigFile := fmt.Sprintf("%s/general_config.json", dbPath)
	general := serializer.New(generalConfigFile, &GeneralConfig{})
	_ = general.Read()

	return general
}

func roundToTwoDecimals(val float64) float64 {
	return math.Round(val*100.0) / 100.0
}

func roundValuesToTowDecimals(input map[string]float64) map[string]float64 {
	rounded := map[string]float64{}
	for key, value := range input {
		rounded[key] = roundToTwoDecimals(value)
	}

	return rounded
}

func NewDatabase() Database {
	paydayConfigFile := fmt.Sprintf("%s/payday_config.json", dbPath)
	config := serializer.New(paydayConfigFile, &PaydayConfig{})
	_ = config.Read()

	orderingFile := fmt.Sprintf("%s/ordering_config.json", dbPath)
	ordering := serializer.New(orderingFile, &Ordering{})
	_ = ordering.Read()

	transactionsFile := fmt.Sprintf("%s/transactions.json", dbPath)
	transactions := serializer.New(transactionsFile, &[]Transaction{})
	_ = transactions.Read()

	general := readGeneralConfig()

	budgetDataFile := fmt.Sprintf("%s/budget_data.json", dbPath)
	budget := serializer.New(budgetDataFile, &BudgetData{
		Accounts:  make(map[string]float64),
		Envelopes: make(map[string]float64),
	})
	_ = budget.Read()
	budget.V().Accounts = roundValuesToTowDecimals(budget.V().Accounts)
	budget.V().Envelopes = roundValuesToTowDecimals(budget.V().Envelopes)

	return Database{
		budget:       budget,
		config:       config,
		ordering:     ordering,
		transactions: transactions,
		general:      general,
	}
}

// Body Middleware
type IOHandlerFunc[R any] func(http.ResponseWriter, *Database, R)

func withIO[R any](dbPath string, next IOHandlerFunc[R]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req R
		if r.ContentLength > 0 {
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "Invalid request body", http.StatusBadRequest)
				return
			}
		}

		db := NewDatabase()

		// Insert missing accounts and envelopes into the budget
		for _, account := range db.ordering.V().AccountOrder {
			if _, ok := db.budget.V().Accounts[account]; !ok {
				db.budget.V().Accounts[account] = 0.0
			}
		}
		for _, envelope := range db.ordering.V().EnvelopeOrder {
			if _, ok := db.budget.V().Envelopes[envelope]; !ok {
				db.budget.V().Envelopes[envelope] = 0.0
			}
		}

		next(w, &db, req)

		var budgetChanged bool
		var err error
		if budgetChanged, err = db.budget.Write(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if _, err := db.config.Write(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if _, err := db.ordering.Write(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if _, err := db.transactions.Write(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if _, err := db.general.Write(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if budgetChanged {
			if err := saveToGoogleDrive(r.Context(), *db.budget.V(), *db.general.V()); err != nil {
				fmt.Printf("Error saving to google drive %v\n", err)
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}
}

func createToken(general GeneralConfig) *oauth2.Token {
	return &oauth2.Token{
		AccessToken:  general.Token.AccessToken,
		TokenType:    general.Token.TokenType,
		RefreshToken: general.Token.RefreshToken,
		Expiry:       general.Token.Expiry,
	}
}

func getOAuth2Config(general GeneralConfig) *oauth2.Config {
	return &oauth2.Config{
		RedirectURL:  general.HostRootURL + "/api/google-drive-callback",
		ClientID:     general.GoogleDriveClientID,
		ClientSecret: general.GoogleDriveClientSecret,
		Scopes: []string{
			"https://www.googleapis.com/auth/drive.file",
			"https://www.googleapis.com/auth/drive.metadata.readonly",
		},
		Endpoint: google.Endpoint,
	}
}

func getFolderIDByName(srv *drive.Service, folderName string) (string, error) {
	// The query to search for a folder by name and MIME type, excluding trashed items.
	query := fmt.Sprintf("name='%s' and 'root' in parents and mimeType='application/vnd.google-apps.folder' and trashed=false", folderName)

	// Call the Drive API's files.list method.
	// We only request the 'files(id)' field to minimize the response payload.
	r, err := srv.Files.List().
		Q(query).
		Fields("files(id)").
		Do()
	if err != nil {
		return "", fmt.Errorf("failed to retrieve folders: %v", err)
	}

	if len(r.Files) == 0 {
		return "", fmt.Errorf("folder not found: %s", folderName)
	}

	// Note: Folder names are not guaranteed to be unique.
	// This code returns the ID of the first matching folder found.
	return r.Files[0].Id, nil
}

var fileNotFound = errors.New("file not found")

func getFileIDByName(srv *drive.Service, fileName, folderID string) (string, error) {
	query := fmt.Sprintf("'%s' in parents and name = '%s' and trashed = false", folderID, fileName)

	// Use Files.List with the query
	r, err := srv.Files.List().
		Context(context.Background()).
		Q(query).
		Fields("files(id, name)"). // Request only necessary fields
		Do()
	if err != nil {
		return "", fmt.Errorf("failed to retrieve files: %v", err)
	}

	if len(r.Files) == 0 {
		return "", fmt.Errorf("file not found: %s %w", fileName, fileNotFound)
	}

	// Assuming there's only one file with that name in the folder
	return r.Files[0].Id, nil
}

type BudgetCsv struct {
	Type  string
	Name  string
	Value float64
}

func createCsv(budget BudgetData) ([]byte, error) {
	csv := []BudgetCsv{}
	for name, value := range budget.Accounts {
		csv = append(csv, BudgetCsv{Type: "Account", Name: name, Value: value})
	}
	for name, value := range budget.Envelopes {
		csv = append(csv, BudgetCsv{Type: "Envelope", Name: name, Value: value})
	}
	return gocsv.MarshalBytes(&csv)
}

func saveToGoogleDrive(ctx context.Context, budget BudgetData, general GeneralConfig) error {
	if general.GoogleDriveClientID == "" ||
		general.GoogleDriveClientSecret == "" ||
		general.GoogleDrivePath == "" ||
		general.HostRootURL == "" {
		return nil
	}

	csvBytes, err := createCsv(budget)
	if err != nil {
		return fmt.Errorf("unable to create csv %w", err)
	}

	token := createToken(general)
	config := getOAuth2Config(general)
	client := config.Client(ctx, token)

	srv, err := drive.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return fmt.Errorf("unable to create Google drive service %w", err)
	}

	pathId, err := getFolderIDByName(srv, general.GoogleDrivePath)
	if err != nil {
		return fmt.Errorf("getting folder id for %s %w", general.GoogleDrivePath, err)
	}

	mimeType := "text/csv"
	fileName := fmt.Sprintf("%s.csv", general.Name)
	fileId, err := getFileIDByName(srv, fileName, pathId)
	if err != nil {
		if errors.Is(err, fileNotFound) {
			return createDriveFile(srv, mimeType, pathId, fileName, csvBytes)
		}
		return fmt.Errorf("getting file id for %s %w", general.GoogleDrivePath, err)
	}

	return updateDriveFile(srv, mimeType, pathId, fileId, csvBytes)
}

func updateDriveFile(srv *drive.Service, mimeType, pathId, fileId string, data []byte) error {
	fileMetadata := &drive.File{}
	_, err := srv.Files.
		Update(fileId, fileMetadata).
		Media(bytes.NewReader(data), googleapi.ContentType(mimeType)).
		Do()
	if err != nil {
		return fmt.Errorf("updating %s s %w", fileMetadata.Name, err)
	}

	return nil
}

func createDriveFile(srv *drive.Service, mimeType, pathId, fileName string, data []byte) error {
	fileMetadata := &drive.File{
		Name:     fileName,
		MimeType: mimeType,
		Parents:  []string{pathId},
	}

	_, err := srv.Files.Create(fileMetadata).
		Media(bytes.NewReader(data)).
		Do()
	if err != nil {
		return fmt.Errorf("creating %s s %w", fileMetadata.Name, err)
	}

	return nil
}

// Handlers
func budgetDataHandler(w http.ResponseWriter, db *Database, _ struct{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(db.budget)
}

func ordersDataHandler(w http.ResponseWriter, db *Database, _ struct{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(db.ordering)
}

func generalConfigHandler(w http.ResponseWriter, db *Database, _ struct{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(db.general)
}

func getAllConfigsHandler(w http.ResponseWriter, db *Database, _ struct{}) {
	allConfigs := AllConfigs{
		General:  *db.general.V(),
		Ordering: *db.ordering.V(),
		Payday:   *db.config.V(),
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(allConfigs)
}

func saveAllConfigsHandler(w http.ResponseWriter, db *Database, req AllConfigs) {
	// Validate for duplicate account names
	accountNames := make(map[string]bool)
	for _, acc := range req.Ordering.AccountOrder {
		if accountNames[acc] {
			http.Error(w, fmt.Sprintf("Duplicate account name: %s", acc), http.StatusBadRequest)
			return
		}
		accountNames[acc] = true
	}

	// Validate for duplicate envelope names
	envelopeNames := make(map[string]bool)
	for _, env := range req.Ordering.EnvelopeOrder {
		if envelopeNames[env] {
			http.Error(w, fmt.Sprintf("Duplicate envelope name: %s", env), http.StatusBadRequest)
			return
		}
		envelopeNames[env] = true
	}

	*db.general.V() = req.General
	*db.ordering.V() = req.Ordering
	*db.config.V() = req.Payday
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Configuration saved successfully")
}

func orderingHandler(w http.ResponseWriter, db *Database, _ struct{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(db.ordering)
}

func transactionsHandler(w http.ResponseWriter, db *Database, _ struct{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(db.transactions)
}

type paydayPayload struct {
	Name string `json:"name"`
}

func paydayHandler(w http.ResponseWriter, db *Database, req paydayPayload) {
	// Find the selected payday
	var selectedPayday *Payday
	for _, p := range db.config.V().Paydays {
		if p.Name == req.Name {
			selectedPayday = &p
			break
		}
	}

	if selectedPayday == nil {
		http.Error(w, fmt.Sprintf("Payday '%s' not found in config", req.Name), http.StatusBadRequest)
		return
	}

	budgetOrig := db.budget.V().Clone()

	// Apply deposits
	totalAccountDeposits := 0.0
	totalEnvelopeDeposits := 0.0
	depositsBreakdown := make(map[string]float64)

	for _, acc := range selectedPayday.Accounts {
		db.budget.V().Accounts[acc.Name] += acc.Amount
		totalAccountDeposits += acc.Amount
		depositsBreakdown[acc.Name] = acc.Amount
	}

	for envelope, amount := range selectedPayday.Envelopes {
		db.budget.V().Envelopes[envelope] += amount
		totalEnvelopeDeposits += amount
		depositsBreakdown[envelope] = amount
	}

	// We might have a situation where deposits are in envelopes only or in an account only. Only count the money once.
	totalDeposits := math.Max(totalAccountDeposits, totalEnvelopeDeposits)

	// Log transaction
	newTransaction := Transaction{
		ID:             uuid.New().String(),
		Date:           time.Now().Format(time.RFC3339),
		Type:           "Payday",
		Amount:         totalDeposits,
		Description:    fmt.Sprintf("%s deposit", selectedPayday.Name),
		PaydayDeposits: depositsBreakdown,
		Accounts:       budgetOrig.Accounts,
		Envelopes:      budgetOrig.Envelopes,
	}
	*db.transactions.V() = append(*db.transactions.V(), newTransaction)

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "%s deposit successful", selectedPayday.Name)
}

type transferPayload struct {
	Source      string             `json:"source"`
	Destination string             `json:"destination"`
	Amount      float64            `json:"amount"`
	Notes       string             `json:"notes"`
	Accounts    map[string]float64 `json:"accounts"`
	Envelopes   map[string]float64 `json:"envelopes"`
}

func transferHandler(w http.ResponseWriter, db *Database, transfer transferPayload) {
	budgetOrig := db.budget.V().Clone()

	if _, ok := db.budget.V().Accounts[transfer.Source]; !ok {
		http.Error(w, fmt.Sprintf("Source account %s doesn't exist", transfer.Source), http.StatusBadRequest)
		return
	}
	if _, ok := db.budget.V().Accounts[transfer.Destination]; !ok {
		http.Error(w, fmt.Sprintf("Destination account %s doesn't exist", transfer.Destination), http.StatusBadRequest)
		return
	}

	// Perform transfer
	if db.budget.V().Accounts[transfer.Source] < transfer.Amount {
		http.Error(w, "Insufficient funds in source account", http.StatusBadRequest)
		return
	}

	db.budget.V().Accounts[transfer.Source] -= transfer.Amount
	db.budget.V().Accounts[transfer.Destination] += transfer.Amount

	// Log transaction
	newTransaction := Transaction{
		ID:            uuid.New().String(),
		Date:          time.Now().Format(time.RFC3339),
		Type:          "Transfer",
		Amount:        transfer.Amount,
		SourceAccount: transfer.Source,
		DestAccount:   transfer.Destination,
		Description:   fmt.Sprintf("Transfer from %s to %s", transfer.Source, transfer.Destination),
		Notes:         transfer.Notes,
		Accounts:      budgetOrig.Accounts,
		Envelopes:     budgetOrig.Envelopes,
	}
	*db.transactions.V() = append(*db.transactions.V(), newTransaction)

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Transfer successful")
}

type spendPayload struct {
	Envelope string  `json:"envelope"`
	Amount   float64 `json:"amount"`
	Notes    string  `json:"notes"`
}

func spendHandler(w http.ResponseWriter, db *Database, spend spendPayload) {
	budgetOrig := db.budget.V().Clone()

	if _, ok := db.budget.V().Envelopes[spend.Envelope]; !ok {
		http.Error(w, fmt.Sprintf("Spend envelope %s doesn't exist", spend.Envelope), http.StatusBadRequest)
		return
	}

	// Perform spending
	if db.budget.V().Envelopes[spend.Envelope] < spend.Amount {
		http.Error(w, "Insufficient funds in selected envelope", http.StatusBadRequest)
		return
	}
	if db.budget.V().Accounts["Checking"] < spend.Amount {
		http.Error(w, "Insufficient funds in checking account", http.StatusBadRequest)
		return
	}

	db.budget.V().Envelopes[spend.Envelope] -= spend.Amount
	db.budget.V().Accounts["Checking"] -= spend.Amount

	// Log transaction
	newTransaction := Transaction{
		ID:            uuid.New().String(),
		Date:          time.Now().Format(time.RFC3339),
		Type:          "Spending",
		Amount:        spend.Amount,
		SourceAccount: "Checking",
		Envelope:      spend.Envelope,
		Description:   fmt.Sprintf("Spent %.2f from %s envelope", spend.Amount, spend.Envelope),
		Notes:         spend.Notes,
		Accounts:      budgetOrig.Accounts,
		Envelopes:     budgetOrig.Envelopes,
	}
	*db.transactions.V() = append(*db.transactions.V(), newTransaction)

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Spending recorded successfully")
}

type envelopeTransferPayload struct {
	Source      string             `json:"source"`
	Destination string             `json:"destination"`
	Amount      float64            `json:"amount"`
	Notes       string             `json:"notes"`
	Accounts    map[string]float64 `json:"accounts"`
	Envelopes   map[string]float64 `json:"envelopes"`
}

func envelopeTransferHandler(w http.ResponseWriter, db *Database, transfer envelopeTransferPayload) {
	budgetOrig := db.budget.V().Clone()

	if _, ok := db.budget.V().Envelopes[transfer.Source]; !ok {
		http.Error(w, fmt.Sprintf("Source envelope %s doesn't exist", transfer.Source), http.StatusBadRequest)
		return
	}
	if _, ok := db.budget.V().Envelopes[transfer.Destination]; !ok {
		http.Error(w, fmt.Sprintf("Dest envelope %s doesn't exist", transfer.Destination), http.StatusBadRequest)
		return
	}

	// Perform transfer
	if db.budget.V().Envelopes[transfer.Source] < transfer.Amount {
		http.Error(w, "Insufficient funds in source envelope", http.StatusBadRequest)
		return
	}

	db.budget.V().Envelopes[transfer.Source] -= transfer.Amount
	db.budget.V().Envelopes[transfer.Destination] += transfer.Amount

	// Log transaction
	newTransaction := Transaction{
		ID:          uuid.New().String(),
		Date:        time.Now().Format(time.RFC3339),
		Type:        "Envelope Transfer",
		Amount:      transfer.Amount,
		Description: fmt.Sprintf("Transfer from %s to %s", transfer.Source, transfer.Destination),
		Notes:       transfer.Notes,
		Accounts:    budgetOrig.Accounts,
		Envelopes:   budgetOrig.Envelopes,
	}
	*db.transactions.V() = append(*db.transactions.V(), newTransaction)

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Transfer successful")
}

type depositPayload struct {
	ToAccount  string  `json:"toAccount"`
	ToEnvelope string  `json:"toEnvelope"`
	Amount     float64 `json:"amount"`
	Notes      string  `json:"notes"`
}

func depositHandler(w http.ResponseWriter, db *Database, req depositPayload) {
	budgetOrig := db.budget.V().Clone()

	if _, ok := db.budget.V().Accounts[req.ToAccount]; !ok {
		http.Error(w, fmt.Sprintf("Deposit account %s doesn't exist", req.ToAccount), http.StatusBadRequest)
		return
	}
	if _, ok := db.budget.V().Envelopes[req.ToEnvelope]; !ok {
		http.Error(w, fmt.Sprintf("Deposit envelope %s doesn't exist", req.ToEnvelope), http.StatusBadRequest)
		return
	}

	// Apply interest
	db.budget.V().Accounts[req.ToAccount] += req.Amount
	db.budget.V().Envelopes[req.ToEnvelope] += req.Amount

	// Log transaction
	newTransaction := Transaction{
		ID:          uuid.New().String(),
		Date:        time.Now().Format(time.RFC3339),
		Type:        "Deposit",
		Amount:      req.Amount,
		DestAccount: req.ToAccount,
		Envelope:    req.ToEnvelope,
		Description: fmt.Sprintf("Deposit: %.2f to %s and %s envelope", req.Amount, req.ToAccount, req.ToEnvelope),
		Notes:       req.Notes,
		Accounts:    budgetOrig.Accounts,
		Envelopes:   budgetOrig.Envelopes,
	}
	*db.transactions.V() = append(*db.transactions.V(), newTransaction)

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Deposit recorded successfully")
}

func performBackup(backupDir string) {
	mu.Lock()
	defer mu.Unlock()

	backupTime := time.Now().Format("2006-01-02-15-04-05")
	currentBackupDir := path.Join(backupDir, backupTime)

	log.Printf("Attempting to create backup directory: %s", currentBackupDir)
	if err := os.MkdirAll(currentBackupDir, 0755); err != nil {
		log.Printf("Error creating backup directory %s: %v", currentBackupDir, err)
		return
	}

	files, err := ioutil.ReadDir(dbPath)
	if err != nil {
		log.Printf("Error reading database directory %s: %v", dbPath, err)
		return
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		sourceFile := path.Join(dbPath, file.Name())
		destFile := path.Join(currentBackupDir, file.Name())

		content, err := ioutil.ReadFile(sourceFile)
		if err != nil {
			log.Printf("Error reading %s for backup: %v", sourceFile, err)
			continue
		}

		if err := ioutil.WriteFile(destFile, content, 0644); err != nil {
			log.Printf("Error writing %s to backup: %v", destFile, err)
		} else {
			log.Printf("Backed up %s to %s", sourceFile, destFile)
		}
	}
}

type rollbackPayload struct {
	TransactionID string `json:"transaction_id"`
}

func rollbackHandler(w http.ResponseWriter, db *Database, req rollbackPayload) {
	// Find the transaction to roll back to
	var rollbackIndex = -1
	for i, tx := range *db.transactions.V() {
		if tx.ID == req.TransactionID {
			rollbackIndex = i
			break
		}
	}

	if rollbackIndex == -1 {
		http.Error(w, "Transaction not found", http.StatusBadRequest)
		return
	}

	// Get the state to rollback to
	rollbackTx := (*db.transactions.V())[rollbackIndex]

	// Overwrite only Accounts and Envelopes with the rolled-back state
	db.budget.V().Accounts = rollbackTx.Accounts
	db.budget.V().Envelopes = rollbackTx.Envelopes

	// Truncate the transaction log
	*db.transactions.V() = (*db.transactions.V())[:rollbackIndex]

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Rollback successful")
}

func googleDriveAuthorizeHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	general := readGeneralConfig()

	googleOauthConfig = getOAuth2Config(*general.V())

	url := googleOauthConfig.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func googleDriveCallbackHandler(w http.ResponseWriter, r *http.Request) {
	state := r.FormValue("state")
	if state != "state-token" {
		http.Error(w, "Invalid state token", http.StatusBadRequest)
		return
	}

	code := r.FormValue("code")
	token, err := googleOauthConfig.Exchange(context.Background(), code)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to exchange token: %s", err.Error()), http.StatusInternalServerError)
		return
	}

	// Save the token
	mu.Lock()
	defer mu.Unlock()
	general := readGeneralConfig()
	general.V().Token.AccessToken = token.AccessToken
	general.V().Token.TokenType = token.TokenType
	general.V().Token.RefreshToken = token.RefreshToken
	general.V().Token.Expiry = token.Expiry

	if _, err := general.Write(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
}

func main() {
	flag.StringVar(&dbPath, "database", "", "Path to the database directory (required)")
	backupDir := flag.String("backup", "", "Path to the backup directory (required)")
	port := flag.Int("port", 80, "Port to listen on")
	flag.Parse()

	if dbPath == "" {
		fmt.Println("Error: The -database command line argument must be passed.")
		flag.Usage()
		os.Exit(1)
	}
	if backupDir == nil || *backupDir == "" {
		fmt.Println("Error: The -backup command line argument must be passed.")
		flag.Usage()
		os.Exit(1)
	}

	// Perform initial backup and schedule recurring backups
	go func() {
		performBackup(*backupDir)
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			performBackup(*backupDir)
		}
	}()

	mux := http.NewServeMux()

	// API endpoints
	mux.HandleFunc("/api/budget",
		withMethod(http.MethodGet,
			withLock(
				withIO[struct{}](dbPath, budgetDataHandler))))
	mux.HandleFunc("/api/orders",
		withMethod(http.MethodGet,
			withLock(
				withIO[struct{}](dbPath, ordersDataHandler))))
	mux.HandleFunc("/api/general-config",
		withMethod(http.MethodGet,
			withLock(
				withIO[struct{}](dbPath, generalConfigHandler))))
	mux.HandleFunc("/api/all-configs",
		withMethod(http.MethodGet,
			withLock(
				withIO[struct{}](dbPath, getAllConfigsHandler))))
	mux.HandleFunc("/api/save-configs",
		withMethod(http.MethodPost,
			withLock(
				withIO[AllConfigs](dbPath, saveAllConfigsHandler))))
	mux.HandleFunc("/api/transactions",
		withMethod(http.MethodGet,
			withLock(
				withIO[struct{}](dbPath, transactionsHandler))))
	mux.HandleFunc("/api/payday",
		withMethod(http.MethodPost,
			withLock(
				withIO[paydayPayload](dbPath, paydayHandler))))
	mux.HandleFunc("/api/transfer",
		withMethod(http.MethodPost,
			withLock(
				withIO[transferPayload](dbPath, transferHandler))))
	mux.HandleFunc("/api/spend",
		withMethod(http.MethodPost,
			withLock(
				withIO[spendPayload](dbPath, spendHandler))))
	mux.HandleFunc("/api/deposit",
		withMethod(http.MethodPost,
			withLock(
				withIO[depositPayload](dbPath, depositHandler))))
	mux.HandleFunc("/api/envelope-transfer",
		withMethod(http.MethodPost,
			withLock(
				withIO[envelopeTransferPayload](dbPath, envelopeTransferHandler))))
	mux.HandleFunc("/api/rollback",
		withMethod(http.MethodPost,
			withLock(
				withIO[rollbackPayload](dbPath, rollbackHandler))))

	mux.HandleFunc("/api/google-drive-authorize", googleDriveAuthorizeHandler)
	mux.HandleFunc("/api/google-drive-callback", googleDriveCallbackHandler)

	// Serve static files (the HTML frontend)
	htmlFS, err := fs.Sub(embeddedFS, "html")
	if err != nil {
		log.Fatal(err)
	}
	mux.Handle("/", http.FileServer(http.FS(htmlFS)))

	log.Printf("Server starting on port %d...\n", *port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", *port), mux))
}
