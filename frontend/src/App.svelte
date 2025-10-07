<script>
  import { onMount } from 'svelte';

  let transactions = [];
  let businessName = '';
  let customerName = '';
  let items = [{ name: '', quantity: 1, price: 0 }];

  const API_URL = 'http://localhost:8000';

  onMount(async () => {
    await fetchTransactions();
  });

  async function fetchTransactions() {
    try {
      const response = await fetch(`${API_URL}/api/transactions`);
      transactions = await response.json() || [];
    } catch (error) {
      console.error('Error fetching transactions:', error);
      transactions = [];
    }
  }

  function addItem() {
    items = [...items, { name: '', quantity: 1, price: 0 }];
  }

  function removeItem(index) {
    items = items.filter((_, i) => i !== index);
  }

  async function submitTransaction() {
    if (!businessName || !customerName || items.length === 0) {
      alert('Please fill in all fields');
      return;
    }

    // Filter valid items
    const validItems = items.filter(item => item.name && item.price > 0);

    if (validItems.length === 0) {
      alert('Please add at least one item with a name and price greater than 0');
      return;
    }

    const transaction = {
      business_name: businessName,
      customer_name: customerName,
      items: validItems
    };

    try {
      const response = await fetch(`${API_URL}/api/transactions`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(transaction),
      });

      if (response.ok) {
        businessName = '';
        customerName = '';
        items = [{ name: '', quantity: 1, price: 0 }];
        await fetchTransactions();
        alert('Transaction created successfully!');
      } else {
        const errorText = await response.text();
        console.error('Server error:', errorText);
        alert(`Error creating transaction: ${response.status} - ${errorText || 'Server error'}`);
      }
    } catch (error) {
      console.error('Error creating transaction:', error);
      alert(`Error creating transaction: ${error.message}. Make sure the backend server is running on port 8000.`);
    }
  }

  function downloadPDF(id) {
    window.open(`${API_URL}/api/pdf/${id}`, '_blank');
  }

  function calculateTotal(transaction) {
    return transaction.items.reduce((sum, item) => sum + (item.price * item.quantity), 0);
  }
</script>

<main>
  <div class="container">
    <h1>Receipt Printer</h1>

    <div class="form-section">
      <h2>Create New Transaction</h2>

      <div class="form-group">
        <label for="businessName">Business Name</label>
        <input
          id="businessName"
          type="text"
          bind:value={businessName}
          placeholder="Enter business name"
        />
      </div>

      <div class="form-group">
        <label for="customerName">Customer Name</label>
        <input
          id="customerName"
          type="text"
          bind:value={customerName}
          placeholder="Enter customer name"
        />
      </div>

      <h3>Items</h3>
      {#each items as item, index}
        <div class="item-row">
          <input
            type="text"
            bind:value={item.name}
            placeholder="Item name"
          />
          <input
            type="number"
            bind:value={item.quantity}
            min="1"
            placeholder="Qty"
          />
          <input
            type="number"
            bind:value={item.price}
            min="0"
            step="0.01"
            placeholder="Price"
          />
          <button class="btn-remove" on:click={() => removeItem(index)}>Remove</button>
        </div>
      {/each}

      <div class="button-group">
        <button class="btn-secondary" on:click={addItem}>Add Item</button>
        <button class="btn-primary" on:click={submitTransaction}>Create Transaction</button>
      </div>
    </div>

    <div class="transactions-section">
      <h2>Recent Transactions</h2>

      {#if transactions.length === 0}
        <p class="no-transactions">No transactions yet. Create one above!</p>
      {:else}
        <div class="transactions-list">
          {#each transactions as transaction}
            <div class="transaction-card">
              <div class="transaction-header">
                <div>
                  <h3>{transaction.business_name}</h3>
                  <p class="customer">Customer: {transaction.customer_name}</p>
                  <p class="date">{new Date(transaction.date).toLocaleString()}</p>
                </div>
                <div class="total">${transaction.total.toFixed(2)}</div>
              </div>

              <div class="items-list">
                {#each transaction.items as item}
                  <div class="item">
                    <span>{item.name}</span>
                    <span>{item.quantity} x ${item.price.toFixed(2)} = ${(item.quantity * item.price).toFixed(2)}</span>
                  </div>
                {/each}
              </div>

              <button class="btn-pdf" on:click={() => downloadPDF(transaction.id)}>
                Download PDF Receipt
              </button>
            </div>
          {/each}
        </div>
      {/if}
    </div>
  </div>
</main>

<style>
  :global(body) {
    margin: 0;
    padding: 0;
    font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
    background: #f5f5f5;
  }

  .container {
    max-width: 1200px;
    margin: 0 auto;
    padding: 20px;
  }

  h1 {
    color: #333;
    text-align: center;
    margin-bottom: 30px;
  }

  h2 {
    color: #444;
    margin-bottom: 20px;
  }

  h3 {
    color: #555;
    margin: 20px 0 10px;
  }

  .form-section {
    background: white;
    padding: 30px;
    border-radius: 8px;
    box-shadow: 0 2px 4px rgba(0,0,0,0.1);
    margin-bottom: 30px;
  }

  .form-group {
    margin-bottom: 20px;
  }

  label {
    display: block;
    margin-bottom: 5px;
    color: #555;
    font-weight: 500;
  }

  input {
    width: 100%;
    padding: 10px;
    border: 1px solid #ddd;
    border-radius: 4px;
    font-size: 14px;
    box-sizing: border-box;
  }

  input:focus {
    outline: none;
    border-color: #4CAF50;
  }

  .item-row {
    display: grid;
    grid-template-columns: 2fr 1fr 1fr auto;
    gap: 10px;
    margin-bottom: 10px;
  }

  .button-group {
    display: flex;
    gap: 10px;
    margin-top: 20px;
  }

  button {
    padding: 10px 20px;
    border: none;
    border-radius: 4px;
    font-size: 14px;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .btn-primary {
    background: #4CAF50;
    color: white;
  }

  .btn-primary:hover {
    background: #45a049;
  }

  .btn-secondary {
    background: #2196F3;
    color: white;
  }

  .btn-secondary:hover {
    background: #0b7dda;
  }

  .btn-remove {
    background: #f44336;
    color: white;
  }

  .btn-remove:hover {
    background: #da190b;
  }

  .btn-pdf {
    background: #FF9800;
    color: white;
    width: 100%;
    margin-top: 15px;
  }

  .btn-pdf:hover {
    background: #e68900;
  }

  .transactions-section {
    background: white;
    padding: 30px;
    border-radius: 8px;
    box-shadow: 0 2px 4px rgba(0,0,0,0.1);
  }

  .no-transactions {
    text-align: center;
    color: #999;
    padding: 40px;
  }

  .transactions-list {
    display: grid;
    gap: 20px;
  }

  .transaction-card {
    border: 1px solid #e0e0e0;
    border-radius: 6px;
    padding: 20px;
    background: #fafafa;
  }

  .transaction-header {
    display: flex;
    justify-content: space-between;
    align-items: start;
    margin-bottom: 15px;
  }

  .transaction-header h3 {
    margin: 0 0 5px 0;
  }

  .customer {
    color: #666;
    margin: 5px 0;
  }

  .date {
    color: #999;
    font-size: 12px;
    margin: 5px 0;
  }

  .total {
    font-size: 24px;
    font-weight: bold;
    color: #4CAF50;
  }

  .items-list {
    background: white;
    padding: 15px;
    border-radius: 4px;
    margin-bottom: 10px;
  }

  .item {
    display: flex;
    justify-content: space-between;
    padding: 8px 0;
    border-bottom: 1px solid #f0f0f0;
  }

  .item:last-child {
    border-bottom: none;
  }
</style>
