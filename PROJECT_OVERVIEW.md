# Receipt Printer - Project Overview

## Application Summary

A fully self-contained receipt printer system for small business transactions. The application allows users to create transaction records with multiple line items and generate professional PDF receipts on demand.

## Architecture

### Technology Stack

#### Backend (Go)
- **Language:** Go 1.21+
- **Web Framework:** Standard library `net/http`
- **Database:** SQLite3 (embedded, no external setup)
- **PDF Generation:** gofpdf library
- **CORS:** rs/cors middleware

#### Frontend (Svelte)
- **Framework:** Svelte 5
- **Build Tool:** Vite
- **Styling:** Component-scoped CSS
- **HTTP Client:** Fetch API

### System Design

```
┌─────────────────┐         ┌─────────────────┐
│  Svelte Frontend│◄───────►│   Go Backend    │
│  (Port 5173)    │  HTTP   │  (Port 8000)    │
└─────────────────┘         └────────┬────────┘
                                     │
                                     ▼
                            ┌─────────────────┐
                            │  SQLite Database│
                            │  (receipts.db)  │
                            └─────────────────┘
```

## Key Features

### 1. Transaction Management
- Create transactions with business and customer information
- Add multiple line items with name, quantity, and price
- Automatic total calculation
- Persistent storage in SQLite database

### 2. PDF Receipt Generation
- Programmatic PDF creation using gofpdf
- Professional receipt layout
- Itemized list with subtotals
- Business and customer information
- Transaction date and time

### 3. User Interface
- Clean, modern responsive design
- Real-time form validation
- Dynamic item management (add/remove)
- Transaction history view
- One-click PDF download

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/transactions` | Retrieve all transactions |
| POST | `/api/transactions` | Create a new transaction |
| GET | `/api/transactions/:id` | Get specific transaction |
| GET | `/api/pdf/:id` | Generate and download PDF |

## Database Schema

### Transactions Table
```sql
CREATE TABLE transactions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    business_name TEXT NOT NULL,
    customer_name TEXT NOT NULL,
    date DATETIME NOT NULL,
    total REAL NOT NULL
);
```

### Items Table
```sql
CREATE TABLE items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    transaction_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    quantity INTEGER NOT NULL,
    price REAL NOT NULL,
    FOREIGN KEY (transaction_id) REFERENCES transactions(id)
);
```

## File Structure

```
GoSvelte Project/
├── backend/
│   ├── go.mod                 # Go module dependencies
│   ├── main.go                # Main server, API, and PDF logic
│   └── receipts.db            # SQLite database (created on first run)
│
├── frontend/
│   ├── src/
│   │   ├── App.svelte         # Main application component
│   │   └── main.js            # Svelte entry point
│   ├── public/
│   ├── package.json           # npm dependencies
│   └── vite.config.js         # Vite configuration
│
├── start-backend.bat          # Windows backend launcher
├── start-frontend.bat         # Windows frontend launcher
├── start-backend.sh           # Unix backend launcher
├── start-frontend.sh          # Unix frontend launcher
├── README.md                  # Setup and usage documentation
├── PROJECT_OVERVIEW.md        # This file
├── SAMPLE_DATA.md            # Test data examples
└── .gitignore                # Git ignore rules
```

## Data Flow

### Creating a Transaction
1. User fills out form in Svelte frontend
2. Frontend validates input data
3. POST request sent to `/api/transactions`
4. Backend inserts transaction and items into SQLite
5. Backend returns created transaction with ID
6. Frontend updates transaction list

### Generating PDF Receipt
1. User clicks "Download PDF Receipt"
2. Frontend opens `/api/pdf/:id` in new window
3. Backend queries transaction and items from database
4. gofpdf generates PDF with formatted receipt
5. PDF streams directly to browser for download

## Security Considerations

- CORS configured for local development (ports 5173 and 8080)
- Input validation on both frontend and backend
- SQL parameterized queries prevent SQL injection
- No authentication (suitable for local/demo use)

## Deployment Notes

### Local Development
- Requires Go and Node.js installed
- Uses embedded SQLite (no database server needed)
- All data stored in local `receipts.db` file

### Production Considerations (Future Enhancements)
- Add authentication/authorization
- Implement rate limiting
- Add input sanitization
- Configure production CORS settings
- Add HTTPS/TLS support
- Implement database backups

## Dependencies

### Go Modules
```
github.com/jung-kurt/gofpdf v1.16.2   # PDF generation
github.com/mattn/go-sqlite3 v1.14.18  # SQLite driver
github.com/rs/cors v1.10.1            # CORS middleware
```

### NPM Packages
```
svelte ^5.0.0          # Svelte framework
vite ^6.0.0            # Build tool
```

## Performance Characteristics

- **Database:** SQLite suitable for thousands of transactions
- **PDF Generation:** ~100-200ms per receipt
- **Frontend:** Instant UI updates with Svelte reactivity
- **Memory:** Minimal footprint (~20MB backend, ~50MB frontend dev)

## Testing Strategy

1. **Manual Testing:** Use sample data from SAMPLE_DATA.md
2. **Backend Testing:** Test API endpoints with curl or Postman
3. **Frontend Testing:** Verify UI interactions and PDF downloads
4. **Integration Testing:** Test full workflow from form to PDF

## Future Enhancements

- [ ] Export transactions to CSV/Excel
- [ ] Email receipt functionality
- [ ] Receipt templates/customization
- [ ] Tax calculation support
- [ ] Multi-currency support
- [ ] Transaction search and filtering
- [ ] Analytics dashboard
- [ ] Barcode/QR code on receipts
- [ ] Print to physical receipt printer
