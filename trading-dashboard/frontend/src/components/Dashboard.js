import React, { useState, useEffect } from 'react';
import { useWebSocket } from '../hooks/useWebSocket';
import { orderAPI } from '../services/api';
import Header from './Header';
import PriceTable from './PriceTable';
import OrderForm from './OrderForm';
import OrdersTable from './OrdersTable';
import '../styles/Dashboard.css';

const Dashboard = () => {
  const { prices, connected } = useWebSocket();
  const [orders, setOrders] = useState([]);
  const [loading, setLoading] = useState(true);

  const fetchOrders = async () => {
    try {
      const response = await orderAPI.getOrders();
      setOrders(response.data);
    } catch (error) {
      console.error('Failed to fetch orders:', error);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchOrders();
  }, []);

  const handleOrderCreated = () => {
    fetchOrders();
  };

  return (
    <div className="dashboard">
      <Header connected={connected} />
      
      <div className="dashboard-content">
        <div className="dashboard-main">
          <PriceTable prices={prices} />
          
          <div className="dashboard-grid">
            <OrderForm 
              availableStocks={prices} 
              onOrderCreated={handleOrderCreated}
            />
          </div>
        </div>
        
        <div className="dashboard-orders">
          {loading ? (
            <div className="loading">Loading orders...</div>
          ) : (
            <OrdersTable orders={orders} />
          )}
        </div>
      </div>
    </div>
  );
};

export default Dashboard;
