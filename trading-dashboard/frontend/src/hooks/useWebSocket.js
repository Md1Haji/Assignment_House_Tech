import { useEffect, useState, useRef } from 'react';
import { connectWebSocket } from '../services/api';

export const useWebSocket = () => {
  const [prices, setPrices] = useState({});
  const [connected, setConnected] = useState(false);
  const wsRef = useRef(null);

  useEffect(() => {
    const ws = connectWebSocket(
      (data) => {
        setPrices(data);
        setConnected(true);
      },
      (error) => {
        console.error('WebSocket error:', error);
        setConnected(false);
      }
    );

    wsRef.current = ws;

    ws.onopen = () => {
      setConnected(true);
    };

    ws.onclose = () => {
      setConnected(false);
    };

    return () => {
      if (ws.readyState === WebSocket.OPEN) {
        ws.close();
      }
    };
  }, []);

  return { prices, connected };
};
