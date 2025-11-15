import React, { useState } from 'react';
import { orderAPI } from '../services/api';
import '../styles/OrderForm.css';

const OrderForm = ({ availableStocks, onOrderCreated }) => {
  const [formData, setFormData] = useState({
    symbol: '',
    side: 'buy',
    quantity: '',
    price: ''
  });
  const [loading, setLoading] = useState(false);
  const [message, setMessage] = useState({ text: '', type: '' });

  const handleSubmit = async (e) => {
    e.preventDefault();
    setLoading(true);
    setMessage({ text: '', type: '' });

    try {
      const orderData = {
        symbol: formData.symbol,
        side: formData.side,
        quantity: parseInt(formData.quantity),
        price: parseFloat(formData.price)
      };

      await orderAPI.createOrder(orderData);
      
      setMessage({ text: 'Order placed successfully!', type: 'success' });
      setFormData({
        symbol: '',
        side: 'buy',
        quantity: '',
        price: ''
      });
      
      if (onOrderCreated) {
        onOrderCreated();
      }
    } catch (error) {
      setMessage({ 
        text: error.response?.data?.error || 'Failed to place order', 
        type: 'error' 
      });
    } finally {
      setLoading(false);
    }
  };

  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData(prev => ({
      ...prev,
      [name]: value
    }));
    
    // Auto-fill price when stock is selected
    if (name === 'symbol' && availableStocks[value]) {
      setFormData(prev => ({
        ...prev,
        price: availableStocks[value].price.toFixed(2)
      }));
    }
  };

  return (
    <div className="order-form-container">
      <h2>Place Order</h2>
      
      {message.text && (
        <div className={`message ${message.type}`}>
          {message.text}
        </div>
      )}
      
      <form onSubmit={handleSubmit} className="order-form">
        <div className="form-row">
          <div className="form-group">
            <label>Stock Symbol</label>
            <select
              name="symbol"
              value={formData.symbol}
              onChange={handleChange}
              required
            >
              <option value="">Select Stock</option>
              {Object.keys(availableStocks).map(symbol => (
                <option key={symbol} value={symbol}>
                  {symbol} - ${availableStocks[symbol]?.price.toFixed(2)}
                </option>
              ))}
            </select>
          </div>
          
          <div className="form-group">
            <label>Side</label>
            <select
              name="side"
              value={formData.side}
              onChange={handleChange}
              required
            >
              <option value="buy">Buy</option>
              <option value="sell">Sell</option>
            </select>
          </div>
        </div>
        
        <div className="form-row">
          <div className="form-group">
            <label>Quantity</label>
            <input
              type="number"
              name="quantity"
              value={formData.quantity}
              onChange={handleChange}
              min="1"
              required
              placeholder="Enter quantity"
            />
          </div>
          
          <div className="form-group">
            <label>Price ($)</label>
            <input
              type="number"
              name="price"
              value={formData.price}
              onChange={handleChange}
              step="0.01"
              min="0.01"
              required
              placeholder="Enter price"
            />
          </div>
        </div>
        
        <button 
          type="submit" 
          className={`btn-submit ${formData.side}`}
          disabled={loading}
        >
          {loading ? 'Placing Order...' : `Place ${formData.side.toUpperCase()} Order`}
        </button>
      </form>
    </div>
  );
};

export default OrderForm;
