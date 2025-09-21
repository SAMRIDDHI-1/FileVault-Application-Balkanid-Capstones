import React, { createContext, useContext, useState, useEffect, ReactNode } from 'react';
import { useMutation, useQuery } from '@apollo/client';
import { LOGIN_MUTATION, REGISTER_MUTATION, ME_QUERY } from '../graphql/auth';

interface User {
  id: string;
  email: string;
  name: string;
  role: string;
  storageQuota: number;
  storageUsed: number;
}

interface AuthContextType {
  user: User | null;
  login: (email: string, password: string) => Promise<void>;
  register: (email: string, password: string, name: string) => Promise<void>;
  logout: () => void;
  loading: boolean;
  isAdmin: boolean;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export const useAuth = () => {
  const context = useContext(AuthContext);
  if (context === undefined) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
};

interface AuthProviderProps {
  children: ReactNode;
}

export const AuthProvider: React.FC<AuthProviderProps> = ({ children }) => {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);

  const [loginMutation] = useMutation(LOGIN_MUTATION);
  const [registerMutation] = useMutation(REGISTER_MUTATION);
  
  const { data: meData, loading: meLoading } = useQuery(ME_QUERY, {
    skip: !localStorage.getItem('token'),
    errorPolicy: 'ignore',
  });

  useEffect(() => {
    if (meData?.me) {
      setUser(meData.me);
    }
    if (!meLoading) {
      setLoading(false);
    }
  }, [meData, meLoading]);

  const login = async (email: string, password: string) => {
    try {
      const { data } = await loginMutation({
        variables: { input: { email, password } },
      });

      if (data?.login) {
        localStorage.setItem('token', data.login.token);
        setUser(data.login.user);
      }
    } catch (error) {
      throw error;
    }
  };

  const register = async (email: string, password: string, name: string) => {
    try {
      const { data } = await registerMutation({
        variables: { input: { email, password, name } },
      });

      if (data?.register) {
        localStorage.setItem('token', data.register.token);
        setUser(data.register.user);
      }
    } catch (error) {
      throw error;
    }
  };

  const logout = () => {
    localStorage.removeItem('token');
    setUser(null);
    window.location.href = '/login';
  };

  const isAdmin = user?.role === 'admin';

  return React.createElement(
    AuthContext.Provider,
    {
      value: {
        user,
        login,
        register,
        logout,
        loading,
        isAdmin,
      },
    },
    children
  );
};