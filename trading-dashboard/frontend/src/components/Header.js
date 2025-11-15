import React from 'react';
import { useAuth } from '../contexts/AuthContext';
import '../styles/Header.css';

const Header = ({ connected }) => {
  const { user, logout } = useAuth();

  return (
    <header className="header">
      <div className="header-content">
        <div className="header-left">
          <h1>📈 Trading Dashboard</h1>
          <div className={`connection-status ${connected ? 'connected' : 'disconnected'}`}>
            <span className="status-dot"></span>
            {connected ? 'Live' : 'Disconnected'}
          </div>
        </div>
        
        <div className="header-right">
          <span className="username">👤 {user?.username}</span>
          <button onClick={logout} className="btn-logout">
            Logout
          </button>
        </div>
      </div>
    </header>
  );
};

export default Header;
