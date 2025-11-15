import React from 'react';
import '../styles/OrdersTable.css';

const OrdersTable = ({ orders }) => {
  const formatDate = (dateString) => {
    const date = new Date(dateString);
    return date.toLocaleString();
  };

  const formatPrice = (price) => {
    return price.toFixed(2);
  };

  if (orders.length === 0) {
    return (
      <div className="orders-table-container">
        <h2>Your Orders</h2>
        <p className="no-orders">No orders placed yet</p>
      </div>
    );
  }

  return (
    <div className="orders-table-container">
      <h2>Your Orders ({orders.length})</h2>
      <div className="table-wrapper">
        <table className="orders-table">
          <thead>
            <tr>
              <th>Time</th>
              <th>Symbol</th>
              <th>Side</th>
              <th>Quantity</th>
              <th>Price</th>
              <th>Total</th>
              <th>Status</th>
            </tr>
          </thead>
          <tbody>
            {orders.map((order) => (
              <tr key={order.id}>
                <td>{formatDate(order.createdAt)}</td>
                <td className="symbol">{order.symbol}</td>
                <td>
                  <span className={`side-badge ${order.side}`}>
                    {order.side.toUpperCase()}
                  </span>
                </td>
                <td>{order.quantity}</td>
                <td>${formatPrice(order.price)}</td>
                <td>${formatPrice(order.quantity * order.price)}</td>
                <td>
                  <span className="status-badge">{order.status}</span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
};

export default OrdersTable;
