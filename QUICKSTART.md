# Quick Start Guide

## 🚀 Get Running in 3 Steps

### Step 1: Install Prerequisites

**You need:**
- **Go 1.21+** → https://go.dev/dl/
- **Node.js 18+** → https://nodejs.org/

**Verify installation:**
```bash
go version
node --version
```

### Step 2: Install Dependencies

**Backend:**
```bash
cd backend
go mod download
```

**Frontend:**
```bash
cd frontend
npm install
```

### Step 3: Start the Application

**Option A - Using Scripts (Easiest):**

*Windows:*
- Double-click `start-backend.bat`
- Double-click `start-frontend.bat`

*macOS/Linux:*
```bash
./start-backend.sh   # Terminal 1
./start-frontend.sh  # Terminal 2
```

**Option B - Manual:**

*Terminal 1 (Backend):*
```bash
cd backend
go run main.go
```

*Terminal 2 (Frontend):*
```bash
cd frontend
npm run dev
```

### Step 4: Use the Application

1. Open browser: **http://localhost:5173**
2. Fill in the form:
   - Business Name: "Joe's Coffee Shop"
   - Customer Name: "John Doe"
   - Add items (Coffee, $3.50, Qty 2)
3. Click **"Create Transaction"**
4. Click **"Download PDF Receipt"**

**That's it! ✅**

---

## 📁 What Was Built

### Backend (Go)
- REST API server on port 8000
- SQLite database for storing transactions
- PDF generation for receipts
- CORS enabled for local development

### Frontend (Svelte)
- Modern UI on port 5173
- Transaction creation form
- Transaction list view
- PDF download functionality

---

## 🔧 Project Files

### Core Application
- `backend/main.go` - Go server with API and PDF logic
- `backend/go.mod` - Go dependencies
- `frontend/src/App.svelte` - Svelte UI component

### Documentation
- `README.md` - Complete setup guide
- `PROJECT_OVERVIEW.md` - Architecture details
- `SAMPLE_DATA.md` - Test data examples
- `TROUBLESHOOTING.md` - Common issues and fixes
- `QUICKSTART.md` - This file

### Utilities
- `start-backend.bat/.sh` - Backend launcher scripts
- `start-frontend.bat/.sh` - Frontend launcher scripts
- `.gitignore` - Git ignore rules

---

## 📊 Test It Out

Use this sample data:

**Transaction 1:**
- Business: Joe's Coffee Shop
- Customer: John Doe
- Items:
  - Coffee, Qty: 2, Price: $3.50
  - Muffin, Qty: 1, Price: $4.00

**Expected Total:** $11.00

Create the transaction and download the PDF to verify everything works!

---

## ❓ Troubleshooting

**Backend won't start?**
- Install Go: https://go.dev/dl/
- Run: `cd backend && go mod download`

**Frontend won't start?**
- Install Node.js: https://nodejs.org/
- Run: `cd frontend && npm install`

**Can't connect?**
- Ensure backend is on port 8000
- Ensure frontend is on port 5173
- Check firewall settings

See `TROUBLESHOOTING.md` for detailed help.

---

## 🎯 What You Can Do

✅ Create transactions with multiple items
✅ View transaction history
✅ Generate PDF receipts
✅ Automatic total calculation
✅ Persistent SQLite storage
✅ Clean, responsive UI

---

## 📝 Tech Stack

- **Backend:** Go + SQLite + gofpdf
- **Frontend:** Svelte + Vite
- **Database:** SQLite (embedded)
- **PDF:** gofpdf library

---

## 🚢 Fully Self-Contained

✅ No cloud services needed
✅ No external databases
✅ No complex setup
✅ Runs entirely locally
✅ Perfect for evaluation

---

**Need more details?** Check out `README.md` or `PROJECT_OVERVIEW.md`
