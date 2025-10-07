# Receipt Printer

A self-contained receipt printer application for small business transactions, built with Go and Svelte. This application allows you to create transaction records and generate PDF receipts programmatically.

## Tech Stack

- **Backend**: Go with embedded SQLite database
- **Frontend**: Svelte with Vite
- **PDF Generation**: gofpdf library
- **Database**: SQLite (embedded, no external setup required)

## Features

- Create transactions with business name, customer name, and multiple items
- Store transactions in SQLite database
- View list of recent transactions
- Generate and download PDF receipts for any transaction
- Clean, modern UI with responsive design
- RESTful API backend

## Prerequisites

- **Go 1.21 or higher** - [Download here](https://go.dev/dl/)
- **Node.js 18+ and npm** - [Download here](https://nodejs.org/)

### Installing Go (if not already installed)

**Windows:**
1. Download Go from https://go.dev/dl/
2. Run the MSI installer
3. Verify installation: `go version`

**macOS:**
```bash
brew install go
```

**Linux:**
```bash
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
```

## Installation & Setup

### 1. Backend Setup

Navigate to the backend directory and install Go dependencies:

```bash
cd backend
go mod download
```

### 2. Frontend Setup

Navigate to the frontend directory and install npm dependencies:

```bash
cd frontend
npm install
```

## Running the Application

### Quick Start (Using Scripts)

**Windows:**
- Double-click `start-backend.bat` to start the backend
- Double-click `start-frontend.bat` to start the frontend

**macOS/Linux:**
```bash
./start-backend.sh   # In one terminal
./start-frontend.sh  # In another terminal
```

### Manual Start

#### 1. Start the Backend Server

From the `backend` directory:

```bash
go run main.go
```

The backend server will start on `http://localhost:8000`

#### 2. Start the Frontend Development Server

From the `frontend` directory:

```bash
npm run dev
```

The frontend will be available at `http://localhost:5173`

#### 3. Access the Application

Open your browser and navigate to `http://localhost:5173`

## Usage

1. **Create a Transaction**:
   - Enter the business name
   - Enter the customer name
   - Add items with name, quantity, and price
   - Click "Add Item" to add more items
   - Click "Create Transaction" to save

2. **View Transactions**:
   - All transactions are displayed below the form
   - Sorted by date (most recent first)

3. **Download PDF Receipt**:
   - Click "Download PDF Receipt" on any transaction card
   - The PDF will be generated and downloaded automatically

## API Endpoints

- `GET /api/transactions` - Get all transactions
- `POST /api/transactions` - Create a new transaction
- `GET /api/transactions/:id` - Get a specific transaction
- `GET /api/pdf/:id` - Generate and download PDF receipt

## Database

The application uses SQLite with two tables:

- `transactions` - Stores transaction headers (business, customer, date, total)
- `items` - Stores line items for each transaction

The database file (`receipts.db`) is created automatically in the `backend` directory on first run.

## Project Structure

```
.
├── backend/
│   ├── go.mod              # Go module dependencies
│   ├── main.go             # Main server and API logic
│   └── receipts.db         # SQLite database (auto-generated)
├── frontend/
│   ├── src/
│   │   └── App.svelte      # Main Svelte component
│   ├── package.json        # npm dependencies
│   └── vite.config.js      # Vite configuration
└── README.md
```

## Testing the Application

1. Start both backend and frontend servers as described above
2. Create a sample transaction:
   - Business Name: "Joe's Coffee Shop"
   - Customer Name: "John Doe"
   - Items:
     - Coffee, Qty: 2, Price: 3.50
     - Muffin, Qty: 1, Price: 4.00
3. Click "Create Transaction"
4. Click "Download PDF Receipt" to verify PDF generation

The PDF should display all transaction details in a formatted receipt layout.

## Clean Shutdown

To stop the servers:
- Backend: Press `Ctrl+C` in the backend terminal
- Frontend: Press `Ctrl+C` in the frontend terminal

## Notes

- The application is fully self-contained with no external dependencies or cloud services
- SQLite database is embedded and requires no separate installation
- All data is stored locally in the `receipts.db` file
- CORS is configured to allow communication between frontend (port 5173) and backend (port 8000)
