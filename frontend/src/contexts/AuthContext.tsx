import React, { createContext, useContext, useState, useEffect } from 'react';
import { User } from '../types';
import { api, setSessionToken } from '../services/api';

interface AuthContextType {
  user: User | null;
  token: string | null;
  loading: boolean;
  loginPassword: (email: string, password: string) => Promise<void>;
  logout: () => Promise<void>;
  isAdmin: boolean;
  isCoordinator: boolean;
  isSubstitute: boolean;
  canManageEvents: boolean;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export const AuthProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [user, setUser] = useState<User | null>(null);
  const [token, setToken] = useState<string | null>(null);
  const [loading, setLoading] = useState<boolean>(false);

  useEffect(() => {
    setSessionToken(token);
  }, [token]);

  const loginPassword = async (email: string, password: string) => {
    setLoading(true);
    try {
      const response = await api.loginPassword(email, password);
      setSessionToken(response.token);
      setToken(response.token);
      setUser(response.user);
    } finally {
      setLoading(false);
    }
  };

  const logout = async () => {
    try {
      await api.logout();
    } finally {
      setSessionToken(null);
      setToken(null);
      setUser(null);
    }
  };

  const isAdmin = user?.role === 'admin';
  const isCoordinator = user?.role === 'coordinator';
  const isSubstitute = user?.role === 'substitute';
  const canManageEvents = isAdmin || isCoordinator || isSubstitute;

  return (
    <AuthContext.Provider value={{ user, token, loading, loginPassword, logout, isAdmin, isCoordinator, isSubstitute, canManageEvents }}>
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = () => {
  const context = useContext(AuthContext);
  if (!context) throw new Error('useAuth deve ser utilizado dentro de AuthProvider');
  return context;
};
