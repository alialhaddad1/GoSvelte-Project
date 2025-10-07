# Troubleshooting Guide

## Common Issues and Solutions

### Backend Issues

#### Problem: "go: command not found"
**Solution:**
- Go is not installed or not in PATH
- Install Go from https://go.dev/dl/
- Verify installation: `go version`
- On Windows, restart terminal after installation

#### Problem: "cannot find package" errors
**Solution:**
```bash
cd backend
go mod download
go mod tidy
```

#### Problem: "database is locked"
**Solution:**
- Close any other instances of the backend server
- Delete `receipts.db` file and restart (will lose data)
- Ensure only one instance is running

#### Problem: Backend starts but API calls fail
**Solution:**
- Check if backend is running on port 8000
- Verify CORS settings in main.go
- Check firewall settings
- Try: `curl http://localhost:8000/api/transactions`

#### Problem: "gcc: command not found" (SQLite driver compilation)
**Solution:**
- **Windows:** Install MinGW or TDM-GCC
- **macOS:** Install Xcode Command Line Tools: `xcode-select --install`
- **Linux:** `sudo apt-get install build-essential` (Ubuntu/Debian)

### Frontend Issues

#### Problem: "npm: command not found"
**Solution:**
- Node.js/npm is not installed
- Install from https://nodejs.org/
- Verify: `node --version` and `npm --version`

#### Problem: Frontend won't start - port already in use
**Solution:**
```bash
# Kill process on port 5173
# Windows:
netstat -ano | findstr :5173
taskkill /PID <PID> /F

# macOS/Linux:
lsof -ti:5173 | xargs kill
```

#### Problem: "Cannot GET /" error
**Solution:**
- Ensure you're accessing http://localhost:5173 (not 8000)
- Check if Vite dev server started successfully
- Clear browser cache

#### Problem: API calls return CORS errors
**Solution:**
- Verify backend is running
- Check CORS configuration in backend/main.go
- Ensure frontend URL matches CORS allowed origins
- Check browser console for specific CORS error

### PDF Generation Issues

#### Problem: PDF downloads are blank
**Solution:**
- Check transaction has items in database
- Verify transaction ID is correct
- Check backend logs for PDF generation errors

#### Problem: PDF won't download
**Solution:**
- Check browser pop-up blocker settings
- Try different browser
- Check browser download settings
- Verify backend endpoint: `http://localhost:8000/api/pdf/1`

#### Problem: PDF formatting issues
**Solution:**
- Ensure gofpdf module is properly installed
- Check character encoding (use ASCII/Latin characters)
- Review PDF generation code in main.go

### Database Issues

#### Problem: "no such table" errors
**Solution:**
- Delete receipts.db file
- Restart backend (tables will be auto-created)
- Verify initDB() function runs on startup

#### Problem: Data not persisting
**Solution:**
- Check file permissions on receipts.db
- Ensure backend isn't crashing after requests
- Check database file path in main.go

#### Problem: Cannot open database file
**Solution:**
```bash
# Check permissions
ls -la backend/receipts.db

# Fix permissions (Unix)
chmod 644 backend/receipts.db
```

### Network/Connectivity Issues

#### Problem: Frontend can't connect to backend
**Solution:**
1. Verify backend is running: `curl http://localhost:8000/api/transactions`
2. Check API_URL in App.svelte matches backend address
3. Ensure both servers are running
4. Check firewall/antivirus settings

#### Problem: Mixed content errors (HTTPS/HTTP)
**Solution:**
- Ensure both frontend and backend use same protocol (HTTP)
- For local development, both should use http://localhost

### Installation Issues

#### Problem: npm install fails
**Solution:**
```bash
# Clear npm cache
npm cache clean --force

# Delete node_modules and package-lock.json
rm -rf node_modules package-lock.json

# Reinstall
npm install
```

#### Problem: go mod download fails
**Solution:**
```bash
# Clear module cache
go clean -modcache

# Re-download
go mod download

# Verify go.mod
go mod verify
```

## Verification Steps

### Backend Health Check
```bash
# Test if backend is running
curl http://localhost:8000/api/transactions

# Should return: [] or list of transactions
```

### Frontend Health Check
1. Open http://localhost:5173
2. Should see "Receipt Printer" heading
3. Form should be visible

### Database Health Check
```bash
cd backend

# SQLite CLI (if installed)
sqlite3 receipts.db "SELECT COUNT(*) FROM transactions;"
```

### Full System Check
1. Backend running on port 8000 ✓
2. Frontend running on port 5173 ✓
3. Can create transaction ✓
4. Transaction appears in list ✓
5. Can download PDF ✓

## Debugging Tips

### Enable Verbose Logging

**Backend (main.go):**
```go
// Add at start of handlers
log.Printf("Received %s request to %s", r.Method, r.URL.Path)
```

**Frontend (App.svelte):**
```javascript
// Add to catch blocks
console.error('Detailed error:', error);
```

### Check Process Status
```bash
# Windows
netstat -ano | findstr "8000 5173"

# macOS/Linux
lsof -i :8000
lsof -i :5173
```

### Browser DevTools
1. Open browser DevTools (F12)
2. Check Console tab for JavaScript errors
3. Check Network tab for failed requests
4. Verify API responses in Network tab

### Database Inspection
```bash
# View all transactions
sqlite3 backend/receipts.db "SELECT * FROM transactions;"

# View all items
sqlite3 backend/receipts.db "SELECT * FROM items;"
```

## Getting Help

If issues persist:

1. **Check Logs:**
   - Backend: Check terminal output where backend is running
   - Frontend: Check browser console (F12)

2. **Restart Everything:**
   - Stop both servers (Ctrl+C)
   - Delete receipts.db
   - Restart backend, then frontend

3. **Clean Install:**
   ```bash
   # Backend
   cd backend
   go clean -modcache
   go mod download

   # Frontend
   cd frontend
   rm -rf node_modules package-lock.json
   npm install
   ```

4. **System Requirements:**
   - Go 1.21+ installed and in PATH
   - Node.js 18+ installed
   - At least 100MB free disk space
   - Ports 8000 and 5173 available

## Error Messages Reference

| Error | Meaning | Solution |
|-------|---------|----------|
| EADDRINUSE | Port already in use | Kill process or use different port |
| ECONNREFUSED | Can't connect to server | Start backend server |
| 404 Not Found | Endpoint doesn't exist | Check API URL and endpoint |
| 500 Internal Server Error | Backend error | Check backend logs |
| CORS policy error | Cross-origin blocked | Check CORS config |
| sqlite3: no such table | Database not initialized | Restart backend |
