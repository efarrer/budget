# Personal Budgeting Application

## Overview

This project is a web-based personal budgeting application with a Go backend and a JavaScript frontend. It's a
single-page application (SPA) that helps users manage their finances through accounts, envelopes (budget categories),
and transactions.

## Features

*   **Dashboard:** The main page provides a comprehensive overview of the user's budget, including:
    *   Budget name
    *   Accounts and their balances
    *   Envelopes and their balances
    *   Quick actions like paydays, deposits, and envelope transfers
    *   A detailed transaction log
    *   Rollback, statistics, and configuration options

*   **Accounts:** Users can create and manage multiple accounts. Clicking on an account opens a popup for
    transfering funds to a different account. The popup prompts users for a destination account, the amount and a note.
    When the funds are transferred an entry is added to the transaction log.

*   **Envelopes:** Users can create and manage envelopes for different spending categories. Clicking on an envelope opens a popup for
    recording a spend. The popup prompts users for the amount and a note.  When the funds are deducted an entry is added to the transaction log.

*   **Actions:** Users can record a payday (that is user configured) record a one-off deposit, or transfer funds between
    envelopes.
  *   **Payday:** When a payday is selected the configured amounts are deposited in zero or more accounts and zero or more
      envelopes.
  *   **Deposit:** When the "Record Deposit" button is clicked a popup prompts the user for a To account a To envelope an amount
      and a note. The money is deposited in the account and envelope and a transaction is recorded to the transaction
      log.
  *   **Envelope Transfer:** When the Transfer button is clicked a popup prompts the user for a From envelop a To envelope an amount
      and a note. The money is moved between envelopes and a transaction is recorded to the transaction log.
*   **Transaction Log:** The transaction log shows the existing transactions including the Date, Type, Description,
      Amount and Notes.
*   **Rollback:** When the Rollback is clicked a popup shows the transaction log with buttons labeled "Rolback to here"
      buttons between each line. When the button is clicked it undoes the transactions to that point by restoring the
      account and envelope balances to the state they were in just before the selected transaction. The main page is
      refreshed with the updated values.
*   **Statistics:** When the Statistics button is clicked a popup displays visual charts of the user's financial
      history. It includes graphs for Spending Over Time, Income Over Time, and Net Cash Flow. Users can toggle between
      Daily, Weekly, Monthly, and Quarterly views to see aggregated data points. Every point on the graph is hoverable,
      and hovering over a point opens a popup showing the date span, the total/averaged value for that period, and the
      detailed transaction log items that contributed to that data point's value. The statistics are read-only and
      derived entirely from the transaction log.
*   **Configuration:** The application has a configuration popup where users can configure the budget app. All
      configuration
      is autosaved on every change. When the configuration popup is closed the data on the main page is refreshed to
      reflect the updated configuation saved in the popup. The configuration popup allows the following to be configured:
  *   **General Configuration:** Allows the user to set the Budget Name and fields for getting access to a users Google
      Drive account. Those fields are Client ID, Client Secret, Drive Path and Host Root URL.
  *   **Accounts and Envelopes:** Allows the user to add, remove accounts and envelopes. It also allows the user to
      reorder the accounts and envelopes. Whenever an account or an envelope is added, updated or removed that change is
      automatically reflected in the accounts and envelopes that are displayed in the Payday configuration.
  *   **Payday:** Allows the user to create or remove one or more paydays. Each payday has a name and the amounts that
      will be deposited in each account and envelope. The list of accounts and envelopes are derived from the "Accounts
      and Envelopes" configuration.

*   **Gemini Backup:** Users can add Client ID, Client Secret, Drive Path, and Host Root URL and then authorize the
    budget to access their Google Drive account. This access is used by the budget to backup the current account and
    envelope values to Google Drive so they can be queried by Gemini.

## Project Structure

*   `cmd/budget/main.go`: The Go backend server.
*   `database/`: Contains the JSON files used as a database.
*   `cmd/budget/html/`: Contains the frontend HTML, JavaScript, and CSS files.
*   `backup/`: Contains backups of the database.

## Building and Running

1.  **Build the Go backend:**
    ```bash
    go build -o budget ./cmd/budget
    ```
2.  **Run the server:**
    ```bash
    ./budget -database ./database -backup ./backup -port 8080
    ```
3.  **Access the frontend:**
    Open a web browser and navigate to `http://localhost:8080` (or the port you specified with the `-port` flag).

## Development Conventions

*   **Backend:** The Go backend follows standard conventions. Handlers use `withIO` middleware for automatic loading and saving of configuration data to JSON files.

*   **Frontend:** The frontend is a modern JavaScript application using modules and Tailwind CSS for styling. It is designed to be responsive and work on both desktop and mobile browsers. The code is organized into the following files:
    *   `app.js`: The main application logic, including event handling and UI updates.
    *   `api.js`: Functions for communicating with the backend API.
    *   `ui.js`: Functions for manipulating the UI, such as opening and closing modals.
    *   `constants.js`: Application-wide constants.
    * Note that all of the frontend files are embedded in the Go binary at compile time. Any changes to the html files
      won't be visible until the server is recompiled and restarted.

*   **API:** The frontend communicates with the backend via a JSON API with endpoints prefixed with `/api`.
