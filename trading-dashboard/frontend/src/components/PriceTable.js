import React, { useState, useEffect } from 'react';
import '../styles/PriceTable.css';

const PriceTable = ({ prices }) => {
  const [priceChanges, setPriceChanges] = useState({});

  useEffect(() => {
    const newChanges = {};
    Object.keys(prices).forEach(symbol => {
      const currentPrice = prices[symbol]?.price;
      const prevPrice = priceChanges[symbol]?.prevPrice;
      
      if (prevPrice !== undefined && currentPrice !== prevPrice) {
        newChanges[symbol] = {
          direction: currentPrice > prevPrice ? 'up' : 'down',
          prevPrice: currentPrice
        };
      } else if (prevPrice === undefined) {
        newChanges[symbol] = {
          direction: 'neutral',
          prevPrice: currentPrice
        };
      } else {
        newChanges[symbol] = priceChanges[symbol];
      }
    });
    setPriceChanges(newChanges);
  }, [prices]);

  const formatPrice = (price) => {
    return price ? price.toFixed(2) : '0.00';
  };

  const formatChange = (change) => {
    return change ? (change >= 0 ? '+' : '') + change.toFixed(2) : '0.00';
  };

  const formatPercent = (percent) => {
    return percent ? (percent >= 0 ? '+' : '') + percent.toFixed(2) + '%' : '0.00%';
  };

  return (
    <div className="price-table-container">
      <h2>Live Stock Prices</h2>
      <table className="price-table">
        <thead>
          <tr>
            <th>Symbol</th>
            <th>Price</th>
            <th>Change</th>
            <th>Change %</th>
            <th>Volume</th>
          </tr>
        </thead>
        <tbody>
          {Object.entries(prices).map(([symbol, data]) => {
            const direction = priceChanges[symbol]?.direction || 'neutral';
            return (
              <tr key={symbol} className={`price-row ${direction}`}>
                <td className="symbol">{symbol}</td>
                <td className="price">${formatPrice(data.price)}</td>
                <td className={`change ${data.change >= 0 ? 'positive' : 'negative'}`}>
                  {formatChange(data.change)}
                </td>
                <td className={`change ${data.changePercent >= 0 ? 'positive' : 'negative'}`}>
                  {formatPercent(data.changePercent)}
                </td>
                <td>{data.volume?.toLocaleString()}</td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
};

export default PriceTable;
