import React from 'react';
import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { AuthProvider } from './contexts/AuthContext';
import { ToastProvider } from './contexts/ToastContext';
import { Navbar } from './components/common/Navbar';
import { Footer } from './components/common/Footer';

// Public pages
import { HomePage } from './pages/public/HomePage';
import { CommunitiesPage } from './pages/public/CommunitiesPage';
import { PastoralsPage } from './pages/public/PastoralsPage';
import { PasswordPage } from './pages/public/PasswordPage';

// Admin pages
import { AdminLayout } from './pages/admin/AdminLayout';
import { DashboardPage } from './pages/admin/DashboardPage';
import { AdminEventsPage } from './pages/admin/AdminEventsPage';
import { ApprovalsPage } from './pages/admin/ApprovalsPage';
import { ReservationsPage } from './pages/admin/ReservationsPage';
import { WaitlistPage } from './pages/admin/WaitlistPage';
import { PeoplePage } from './pages/admin/PeoplePage';
import { PastoralsAdminPage } from './pages/admin/PastoralsAdminPage';
import { SocialMediaPage } from './pages/admin/SocialMediaPage';
import { AuditLogsPage } from './pages/admin/AuditLogsPage';
import { SettingsPage } from './pages/admin/SettingsPage';

const PublicLayout: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  return (
    <div className="min-h-screen flex flex-col bg-slate-50 text-slate-800">
      <Navbar />
      <main className="flex-1 max-w-7xl w-full mx-auto px-4 sm:px-6 lg:px-8 py-8">
        {children}
      </main>
      <Footer />
    </div>
  );
};

export const App: React.FC = () => {
  return (
    <AuthProvider>
      <ToastProvider>
        <BrowserRouter>
          <Routes>
            {/* Public Agenda Routes */}
            <Route
              path="/"
              element={
                <PublicLayout>
                  <HomePage />
                </PublicLayout>
              }
            />
            <Route
              path="/comunidades"
              element={
                <PublicLayout>
                  <CommunitiesPage />
                </PublicLayout>
              }
            />
            <Route
              path="/pastorais"
              element={
                <PublicLayout>
                  <PastoralsPage />
                </PublicLayout>
              }
            />

            <Route path="/recuperar-senha" element={<PublicLayout><PasswordPage /></PublicLayout>} />
            <Route path="/definir-senha" element={<PublicLayout><PasswordPage reset /></PublicLayout>} />

            {/* Admin Portal Routes */}
            <Route
              path="/admin"
              element={
                <PublicLayout>
                  <AdminLayout />
                </PublicLayout>
              }
            >
              <Route index element={<Navigate to="eventos" replace />} />
              <Route path="visao-geral" element={<DashboardPage />} />
              <Route path="eventos" element={<AdminEventsPage />} />
              <Route path="aprovacoes" element={<ApprovalsPage />} />
              <Route path="reservas" element={<ReservationsPage />} />
              <Route path="fila-espera" element={<WaitlistPage />} />
              <Route path="pessoas" element={<PeoplePage />} />
              <Route path="pastorais" element={<PastoralsAdminPage />} />
              <Route path="redes-sociais" element={<SocialMediaPage />} />
              <Route path="auditoria" element={<AuditLogsPage />} />
              <Route path="configuracoes" element={<SettingsPage />} />
            </Route>

            {/* Fallback */}
            <Route path="*" element={<Navigate to="/" replace />} />
          </Routes>
        </BrowserRouter>
      </ToastProvider>
    </AuthProvider>
  );
};

export default App;

