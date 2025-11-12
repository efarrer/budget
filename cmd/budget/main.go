package main

import (
	"embed"
	"encoding/json"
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

	"github.com/google/uuid"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

var (
	googleOauthConfig *oauth2.Config
	oauth2Token       *oauth2.Token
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

type GeneralConfig struct {
	Name                    string `json:"name"`
	GoogleDriveClientID     string `json:"google_drive_client_id"`
	GoogleDriveClientSecret string `json:"google_drive_client_secret"`
	GoogleDrivePath         string `json:"google_drive_path"`
	HostRootURL             string `json:"host_root_url"`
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

// Helper function to read a JSON file
func readJSON(filename string, v interface{}) error {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("could not read file %s: %w", filename, err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("could not unmarshal JSON from %s: %w", filename, err)
	}
	return nil
}

// Helper function to write to a JSON file
func writeJSON(filename string, v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("could not marshal JSON: %w", err)
	}
	if err := ioutil.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("could not write file %s: %w", filename, err)
	}
	return nil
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
	budget       BudgetData
	config       PaydayConfig
	ordering     Ordering
	transactions []Transaction
	general      GeneralConfig
}

func NewDatabase() Database {
	return Database{
		budget: BudgetData{
			Accounts:  make(map[string]float64),
			Envelopes: make(map[string]float64),
		},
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

		budgetDataFile := fmt.Sprintf("%s/budget_data.json", dbPath)
		paydayConfigFile := fmt.Sprintf("%s/payday_config.json", dbPath)
		orderingFile := fmt.Sprintf("%s/ordering_config.json", dbPath)
		transactionsFile := fmt.Sprintf("%s/transactions.json", dbPath)
		generalConfigFile := fmt.Sprintf("%s/general_config.json", dbPath)

		db := NewDatabase()
		_ = readJSON(budgetDataFile, &db.budget)
		_ = readJSON(paydayConfigFile, &db.config)
		_ = readJSON(orderingFile, &db.ordering)
		_ = readJSON(transactionsFile, &db.transactions)
		_ = readJSON(generalConfigFile, &db.general)

		// Insert missing accounts and envelopes into the budget
		for _, account := range db.ordering.AccountOrder {
			if _, ok := db.budget.Accounts[account]; !ok {
				db.budget.Accounts[account] = 0.0
			}
		}
		for _, envelope := range db.ordering.EnvelopeOrder {
			if _, ok := db.budget.Envelopes[envelope]; !ok {
				db.budget.Envelopes[envelope] = 0.0
			}
		}

		next(w, &db, req)

		if err := writeJSON(budgetDataFile, db.budget); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := writeJSON(paydayConfigFile, db.config); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := writeJSON(orderingFile, db.ordering); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := writeJSON(transactionsFile, db.transactions); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := writeJSON(fmt.Sprintf("%s/general_config.json", dbPath), db.general); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := writeJSON(generalConfigFile, db.general); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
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
		General:  db.general,
		Ordering: db.ordering,
		Payday:   db.config,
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

	db.general = req.General
	db.ordering = req.Ordering
	db.config = req.Payday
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
	for _, p := range db.config.Paydays {
		if p.Name == req.Name {
			selectedPayday = &p
			break
		}
	}

	if selectedPayday == nil {
		http.Error(w, fmt.Sprintf("Payday '%s' not found in config", req.Name), http.StatusBadRequest)
		return
	}

	budgetOrig := db.budget.Clone()

	// Apply deposits
	totalAccountDeposits := 0.0
	totalEnvelopeDeposits := 0.0
	depositsBreakdown := make(map[string]float64)

	for _, acc := range selectedPayday.Accounts {
		db.budget.Accounts[acc.Name] += acc.Amount
		totalAccountDeposits += acc.Amount
		depositsBreakdown[acc.Name] = acc.Amount
	}

	for envelope, amount := range selectedPayday.Envelopes {
		db.budget.Envelopes[envelope] += amount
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
	db.transactions = append(db.transactions, newTransaction)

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
	budgetOrig := db.budget.Clone()

	if _, ok := db.budget.Accounts[transfer.Source]; !ok {
		http.Error(w, fmt.Sprintf("Source account %s doesn't exist", transfer.Source), http.StatusBadRequest)
		return
	}
	if _, ok := db.budget.Accounts[transfer.Destination]; !ok {
		http.Error(w, fmt.Sprintf("Destination account %s doesn't exist", transfer.Destination), http.StatusBadRequest)
		return
	}

	// Perform transfer
	if db.budget.Accounts[transfer.Source] < transfer.Amount {
		http.Error(w, "Insufficient funds in source account", http.StatusBadRequest)
		return
	}

	db.budget.Accounts[transfer.Source] -= transfer.Amount
	db.budget.Accounts[transfer.Destination] += transfer.Amount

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
	db.transactions = append(db.transactions, newTransaction)

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Transfer successful")
}

type spendPayload struct {
	Envelope string  `json:"envelope"`
	Amount   float64 `json:"amount"`
	Notes    string  `json:"notes"`
}

func spendHandler(w http.ResponseWriter, db *Database, spend spendPayload) {
	budgetOrig := db.budget.Clone()

	if _, ok := db.budget.Envelopes[spend.Envelope]; !ok {
		http.Error(w, fmt.Sprintf("Spend envelope %s doesn't exist", spend.Envelope), http.StatusBadRequest)
		return
	}

	// Perform spending
	if db.budget.Envelopes[spend.Envelope] < spend.Amount {
		http.Error(w, "Insufficient funds in selected envelope", http.StatusBadRequest)
		return
	}
	if db.budget.Accounts["Checking"] < spend.Amount {
		http.Error(w, "Insufficient funds in checking account", http.StatusBadRequest)
		return
	}

	db.budget.Envelopes[spend.Envelope] -= spend.Amount
	db.budget.Accounts["Checking"] -= spend.Amount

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
	db.transactions = append(db.transactions, newTransaction)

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
	budgetOrig := db.budget.Clone()

	if _, ok := db.budget.Envelopes[transfer.Source]; !ok {
		http.Error(w, fmt.Sprintf("Source envelope %s doesn't exist", transfer.Source), http.StatusBadRequest)
		return
	}
	if _, ok := db.budget.Envelopes[transfer.Destination]; !ok {
		http.Error(w, fmt.Sprintf("Dest envelope %s doesn't exist", transfer.Destination), http.StatusBadRequest)
		return
	}

	// Perform transfer
	if db.budget.Envelopes[transfer.Source] < transfer.Amount {
		http.Error(w, "Insufficient funds in source envelope", http.StatusBadRequest)
		return
	}

	db.budget.Envelopes[transfer.Source] -= transfer.Amount
	db.budget.Envelopes[transfer.Destination] += transfer.Amount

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
	db.transactions = append(db.transactions, newTransaction)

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
	budgetOrig := db.budget.Clone()

	if _, ok := db.budget.Accounts[req.ToAccount]; !ok {
		http.Error(w, fmt.Sprintf("Deposit account %s doesn't exist", req.ToAccount), http.StatusBadRequest)
		return
	}
	if _, ok := db.budget.Envelopes[req.ToEnvelope]; !ok {
		http.Error(w, fmt.Sprintf("Deposit envelope %s doesn't exist", req.ToEnvelope), http.StatusBadRequest)
		return
	}

	// Apply interest
	db.budget.Accounts[req.ToAccount] += req.Amount
	db.budget.Envelopes[req.ToEnvelope] += req.Amount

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
	db.transactions = append(db.transactions, newTransaction)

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
	for i, tx := range db.transactions {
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
	rollbackTx := db.transactions[rollbackIndex]

	// Overwrite only Accounts and Envelopes with the rolled-back state
	db.budget.Accounts = rollbackTx.Accounts
	db.budget.Envelopes = rollbackTx.Envelopes

	// Truncate the transaction log
	db.transactions = db.transactions[:rollbackIndex]

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Rollback successful")
}

func googleDriveAuthorizeHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	generalConfigFile := fmt.Sprintf("%s/general_config.json", dbPath)
	var general GeneralConfig
	if err := readJSON(generalConfigFile, &general); err != nil {
		http.Error(w, "Unable to read general config", http.StatusInternalServerError)
		return
	}

	googleOauthConfig = &oauth2.Config{
		RedirectURL:  general.HostRootURL + "/api/google-drive-callback",
		ClientID:     general.GoogleDriveClientID,
		ClientSecret: general.GoogleDriveClientSecret,
		Scopes:       []string{"https://www.googleapis.com/auth/drive.file"},
		Endpoint:     google.Endpoint,
	}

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
	token, err := googleOauthConfig.Exchange(r.Context(), code)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to exchange token: %s", err.Error()), http.StatusInternalServerError)
		return
	}

	oauth2Token = token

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
