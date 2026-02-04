package main

import (
	"budget/serializer"
	"bytes"
	"context"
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

	"github.com/gocarina/gocsv"
	"github.com/google/uuid"
)

//go:embed html
var embeddedFS embed.FS

// A mutex is used to ensure thread-safe access to the JSON files
var mu sync.Mutex

var dbPath string

// Budget data structures
type BudgetItem struct {
	Name               string  `json:"name"`
	Balance            float64 `json:"balance"`
	RecommendedMaximum float64 `json:"recommendedMaximum"`
}

type Payday struct {
	Name      string             `json:"name"`
	Accounts  map[string]float64 `json:"accounts"`
	Envelopes map[string]float64 `json:"envelopes"`
}

type Budget struct {
	Name          string       `json:"name"`
	CsvUploadUrl  string       `json:"csv_upload_url"`
	Accounts      []BudgetItem `json:"accounts"`
	Envelopes     []BudgetItem `json:"envelopes"`
	Paydays       []Payday     `json:"paydays"`
	AccountOrder  []string     `json:"accountOrder"`
	EnvelopeOrder []string     `json:"envelopeOrder"`
}

func (b *Budget) ToBudgetData() BudgetData {
	accounts := make(map[string]float64)
	for _, acc := range b.Accounts {
		accounts[acc.Name] = acc.Balance
	}

	envelopes := make(map[string]float64)
	for _, env := range b.Envelopes {
		envelopes[env.Name] = env.Balance
	}

	return BudgetData{
		Accounts:  accounts,
		Envelopes: envelopes,
	}
}

type BudgetData struct {
	Accounts  map[string]float64 `json:"accounts"`
	Envelopes map[string]float64 `json:"envelopes"`
}

func (b *Budget) UpdateFromBudgetData(data BudgetData) {
	for i := range b.Accounts {
		if val, ok := data.Accounts[b.Accounts[i].Name]; ok {
			b.Accounts[i].Balance = val
		}
	}
	for i := range b.Envelopes {
		if val, ok := data.Envelopes[b.Envelopes[i].Name]; ok {
			b.Envelopes[i].Balance = val
		}
	}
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
	budget       *serializer.Serializer[Budget]
	transactions *serializer.Serializer[[]Transaction]
}

func roundToTwoDecimals(val float64) float64 {
	return math.Round(val*100.0) / 100.0
}

func NewDatabase() Database {
	transactionsFile := fmt.Sprintf("%s/transactions.json", dbPath)
	transactions := serializer.New(transactionsFile, &[]Transaction{})
	_ = transactions.Read()

	budgetDataFile := fmt.Sprintf("%s/config.json", dbPath)
	budget := serializer.New(budgetDataFile, &Budget{
		Accounts:  make([]BudgetItem, 0),
		Envelopes: make([]BudgetItem, 0),
	})
	_ = budget.Read()
	for i := range budget.V().Accounts {
		budget.V().Accounts[i].Balance = roundToTwoDecimals(budget.V().Accounts[i].Balance)
	}
	for i := range budget.V().Envelopes {
		budget.V().Envelopes[i].Balance = roundToTwoDecimals(budget.V().Envelopes[i].Balance)
	}

	return Database{
		budget:       budget,
		transactions: transactions,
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

		next(w, &db, req)

		var budgetChanged bool
		var err error
		if budgetChanged, err = db.budget.Write(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if _, err := db.transactions.Write(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if budgetChanged {
			if err := uploadCsv(context.Background(), *db.budget.V()); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}
}

type BudgetCsv struct {
	Type  string
	Name  string
	Value float64
}

func createCsv(budget Budget) ([]byte, error) {
	csv := []BudgetCsv{}
	for _, acc := range budget.Accounts {
		csv = append(csv, BudgetCsv{Type: "Account", Name: acc.Name, Value: acc.Balance})
	}
	for _, env := range budget.Envelopes {
		csv = append(csv, BudgetCsv{Type: "Envelope", Name: env.Name, Value: env.Balance})
	}
	return gocsv.MarshalBytes(&csv)
}

func budgetCsvFilename(budget Budget) string {
	return fmt.Sprintf("%s.csv", budget.Name)
}

func uploadCsv(ctx context.Context, budget Budget) error {
	if budget.CsvUploadUrl == "" {
		return nil
	}

	csvBytes, err := createCsv(budget)
	if err != nil {
		return fmt.Errorf("unable to create csv %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, budget.CsvUploadUrl, bytes.NewReader(csvBytes))
	if err != nil {
		return fmt.Errorf("unable to create request %w", err)
	}
	req.Header.Set("Content-Type", "text/csv")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("unable to upload csv %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("upload failed with status %d", resp.StatusCode)
	}

	return nil
}

// Handlers
func getBudgetHandler(w http.ResponseWriter, db *Database, _ struct{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(db.budget.V())
}

func saveBudgetHandler(w http.ResponseWriter, db *Database, req Budget) {
	// Validate for duplicate account names
	accountNames := make(map[string]bool)
	for _, acc := range req.Accounts {
		if accountNames[acc.Name] {
			http.Error(w, fmt.Sprintf("Duplicate account name: %s", acc.Name), http.StatusBadRequest)
			return
		}
		accountNames[acc.Name] = true
	}

	// Validate for duplicate envelope names
	envelopeNames := make(map[string]bool)
	for _, env := range req.Envelopes {
		if envelopeNames[env.Name] {
			http.Error(w, fmt.Sprintf("Duplicate envelope name: %s", env.Name), http.StatusBadRequest)
			return
		}
		envelopeNames[env.Name] = true
	}

	*db.budget.V() = req
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Configuration saved successfully")
}

func transactionsHandler(w http.ResponseWriter, db *Database, _ struct{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(db.transactions)
}

type paydayPayload struct {
	Name string `json:"name"`
}

type transferPayload struct {
	Source      string  `json:"source"`
	Destination string  `json:"destination"`
	Amount      float64 `json:"amount"`
	Notes       string  `json:"notes"`
}

type spendPayload struct {
	Envelope string  `json:"envelope"`
	Amount   float64 `json:"amount"`
	Notes    string  `json:"notes"`
}

type envelopeTransferPayload struct {
	Source      string  `json:"source"`
	Destination string  `json:"destination"`
	Amount      float64 `json:"amount"`
	Notes       string  `json:"notes"`
}

type depositPayload struct {
	ToAccount  string  `json:"toAccount"`
	ToEnvelope string  `json:"toEnvelope"`
	Amount     float64 `json:"amount"`
	Notes      string  `json:"notes"`
}

type rollbackPayload struct {
	TransactionID string `json:"transaction_id"`
}

func paydayHandler(w http.ResponseWriter, db *Database, req paydayPayload) {
	// Find the selected payday
	var selectedPayday *Payday
	for _, p := range db.budget.V().Paydays {
		if p.Name == req.Name {
			selectedPayday = &p
			break
		}
	}

	if selectedPayday == nil {
		http.Error(w, fmt.Sprintf("Payday '%s' not found in config", req.Name), http.StatusBadRequest)
		return
	}

	budgetData := db.budget.V().ToBudgetData()
	budgetOrig := budgetData.Clone()

	// Apply deposits
	totalAccountDeposits := 0.0
	totalEnvelopeDeposits := 0.0
	depositsBreakdown := make(map[string]float64)

	for accName, amount := range selectedPayday.Accounts {
		for i, acc := range db.budget.V().Accounts {
			if acc.Name == accName {
				db.budget.V().Accounts[i].Balance += amount
				totalAccountDeposits += amount
				depositsBreakdown[accName] = amount
				break
			}
		}
	}

	for envelope, amount := range selectedPayday.Envelopes {
		for i, env := range db.budget.V().Envelopes {
			if env.Name == envelope {
				db.budget.V().Envelopes[i].Balance += amount
				totalEnvelopeDeposits += amount
				depositsBreakdown[envelope] = amount
				break
			}
		}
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

func transferHandler(w http.ResponseWriter, db *Database, transfer transferPayload) {
	budgetData := db.budget.V().ToBudgetData()
	budgetOrig := budgetData.Clone()

	sourceAccountIndex := -1
	destAccountIndex := -1
	for i, acc := range db.budget.V().Accounts {
		if acc.Name == transfer.Source {
			sourceAccountIndex = i
		}
		if acc.Name == transfer.Destination {
			destAccountIndex = i
		}
	}

	if sourceAccountIndex == -1 {
		http.Error(w, fmt.Sprintf("Source account %s doesn't exist", transfer.Source), http.StatusBadRequest)
		return
	}
	if destAccountIndex == -1 {
		http.Error(w, fmt.Sprintf("Destination account %s doesn't exist", transfer.Destination), http.StatusBadRequest)
		return
	}

	// Perform transfer
	if db.budget.V().Accounts[sourceAccountIndex].Balance < transfer.Amount {
		http.Error(w, "Insufficient funds in source account", http.StatusBadRequest)
		return
	}

	db.budget.V().Accounts[sourceAccountIndex].Balance -= transfer.Amount
	db.budget.V().Accounts[destAccountIndex].Balance += transfer.Amount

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

func spendHandler(w http.ResponseWriter, db *Database, spend spendPayload) {
	budgetData := db.budget.V().ToBudgetData()
	budgetOrig := budgetData.Clone()

	spendEnvelopeIndex := -1
	for i, env := range db.budget.V().Envelopes {
		if env.Name == spend.Envelope {
			spendEnvelopeIndex = i
			break
		}
	}

	if spendEnvelopeIndex == -1 {
		http.Error(w, fmt.Sprintf("Spend envelope %s doesn't exist", spend.Envelope), http.StatusBadRequest)
		return
	}

	checkingAccountIndex := -1
	for i, acc := range db.budget.V().Accounts {
		if acc.Name == "Checking" {
			checkingAccountIndex = i
			break
		}
	}
	if checkingAccountIndex == -1 {
		http.Error(w, "Checking account not found", http.StatusBadRequest)
		return
	}

	// Perform spending
	if db.budget.V().Envelopes[spendEnvelopeIndex].Balance < spend.Amount {
		http.Error(w, "Insufficient funds in selected envelope", http.StatusBadRequest)
		return
	}
	if db.budget.V().Accounts[checkingAccountIndex].Balance < spend.Amount {
		http.Error(w, "Insufficient funds in checking account", http.StatusBadRequest)
		return
	}

	db.budget.V().Envelopes[spendEnvelopeIndex].Balance -= spend.Amount
	db.budget.V().Accounts[checkingAccountIndex].Balance -= spend.Amount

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

func envelopeTransferHandler(w http.ResponseWriter, db *Database, transfer envelopeTransferPayload) {
	budgetData := db.budget.V().ToBudgetData()
	budgetOrig := budgetData.Clone()

	sourceEnvelopeIndex := -1
	destEnvelopeIndex := -1
	for i, env := range db.budget.V().Envelopes {
		if env.Name == transfer.Source {
			sourceEnvelopeIndex = i
		}
		if env.Name == transfer.Destination {
			destEnvelopeIndex = i
		}
	}

	if sourceEnvelopeIndex == -1 {
		http.Error(w, fmt.Sprintf("Source envelope %s doesn't exist", transfer.Source), http.StatusBadRequest)
		return
	}
	if destEnvelopeIndex == -1 {
		http.Error(w, fmt.Sprintf("Dest envelope %s doesn't exist", transfer.Destination), http.StatusBadRequest)
		return
	}

	// Perform transfer
	if db.budget.V().Envelopes[sourceEnvelopeIndex].Balance < transfer.Amount {
		http.Error(w, "Insufficient funds in source envelope", http.StatusBadRequest)
		return
	}

	db.budget.V().Envelopes[sourceEnvelopeIndex].Balance -= transfer.Amount
	db.budget.V().Envelopes[destEnvelopeIndex].Balance += transfer.Amount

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

func depositHandler(w http.ResponseWriter, db *Database, req depositPayload) {
	budgetData := db.budget.V().ToBudgetData()
	budgetOrig := budgetData.Clone()

	toAccountIndex := -1
	for i, acc := range db.budget.V().Accounts {
		if acc.Name == req.ToAccount {
			toAccountIndex = i
			break
		}
	}
	if toAccountIndex == -1 {
		http.Error(w, fmt.Sprintf("Deposit account %s doesn't exist", req.ToAccount), http.StatusBadRequest)
		return
	}

	toEnvelopeIndex := -1
	for i, env := range db.budget.V().Envelopes {
		if env.Name == req.ToEnvelope {
			toEnvelopeIndex = i
			break
		}
	}
	if toEnvelopeIndex == -1 {
		http.Error(w, fmt.Sprintf("Deposit envelope %s doesn't exist", req.ToEnvelope), http.StatusBadRequest)
		return
	}

	// Apply deposit
	db.budget.V().Accounts[toAccountIndex].Balance += req.Amount
	db.budget.V().Envelopes[toEnvelopeIndex].Balance += req.Amount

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
	db.budget.V().UpdateFromBudgetData(BudgetData{
		Accounts:  rollbackTx.Accounts,
		Envelopes: rollbackTx.Envelopes,
	})

	// Truncate the transaction log
	*db.transactions.V() = (*db.transactions.V())[:rollbackIndex]

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Rollback successful")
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
				withIO[struct{}](dbPath, getBudgetHandler))))
	mux.HandleFunc("/api/save-budget",
		withMethod(http.MethodPost,
			withLock(
				withIO[Budget](dbPath, saveBudgetHandler))))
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

	// Serve static files (the HTML frontend)
	htmlFS, err := fs.Sub(embeddedFS, "html")
	if err != nil {
		log.Fatal(err)
	}
	mux.Handle("/", http.FileServer(http.FS(htmlFS)))

	log.Printf("Server starting on port %d...\n", *port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", *port), mux))
}
