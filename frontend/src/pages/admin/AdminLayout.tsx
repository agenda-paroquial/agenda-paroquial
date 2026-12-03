import React, { useState, useEffect } from 'react';
import { Link, Outlet, useLocation } from 'react-router-dom';
import {
  LayoutDashboard,
  Calendar,
  CheckSquare,
  Building,
  Users,
  UserCheck,
  DoorOpen,
  BookmarkCheck,
  Clock,
  Share2,
  History,
  Settings,
  ChevronRight,
  Shield,
  ArrowLeft,
} from 'lucide-react';
import { useAuth } from '../../contexts/AuthContext';
import { api } from '../../services/api';

export const AdminLayout: React.FC = () => {
  const { user, isAdmin, loading } = useAuth();
  const location = useLocation();

  const [pendingApprovalsCount, setPendingApprovalsCount] = useState<number>(0);

  useEffect(() => {
    if (isAdmin) {
      api.getPendingApprovals()
        .then((list) => setPendingApprovalsCount(list.length))
        .catch(() => {});
    }
  }, [isAdmin, location.pathname]);

  const isActive = (path: string) => location.pathname === path;

  const navItems = [
    { label: 'Visão geral', path: '/admin/visao-geral', icon: LayoutDashboard },
    { label: 'Eventos & Agenda', path: '/admin/eventos', icon: Calendar },
    ...(isAdmin
      ? [
          {
            label: 'Aprovações',
            path: '/admin/aprovacoes',
            icon: CheckSquare,
            badge: pendingApprovalsCount > 0 ? pendingApprovalsCount : undefined,
          },
        ]
      : []),
    { label: 'Espaços & Reservas', path: '/admin/reservas', icon: BookmarkCheck },
    { label: 'Fila de Espera', path: '/admin/fila-espera', icon: Clock },
    { label: 'Cadastro Único (Pessoas)', path: '/admin/pessoas', icon: UserCheck },
    { label: 'Pastorais & Membros', path: '/admin/pastorais', icon: Users },
    { label: 'Redes Sociais', path: '/admin/redes-sociais', icon: Share2 },
    ...(isAdmin
      ? [
          { label: 'Histórico de Ações', path: '/admin/auditoria', icon: History },
          { label: 'Configurações', path: '/admin/configuracoes', icon: Settings },
        ]
      : []),
  ];

  const primary = navItems.filter(item => ['/admin/eventos', '/admin/aprovacoes', '/admin/reservas'].includes(item.path));
  const secondary = navItems.filter(item => !primary.includes(item));

  if (loading) return <p role="status" className="p-6">Verificando acesso…</p>;
  if (!isAdmin) {
    return (
      <div className="min-h-[70vh] flex flex-col items-center justify-center text-center p-6">
        <Shield className="w-16 h-16 text-slate-400 mb-4" />
        <h2 className="text-2xl font-bold text-slate-800">Acesso Restrito</h2>
        <p className="text-sm text-slate-500 max-w-md mt-2">
          Você precisa de permissões administrativas para acessar este painel.
          Entre com sua conta autorizada pelo menu superior.
        </p>
        <Link
          to="/"
          className="mt-6 inline-flex items-center gap-2 bg-slate-900 text-white px-5 py-2.5 rounded-xl text-xs font-semibold"
        >
          <ArrowLeft className="w-4 h-4" />
          Voltar para a Agenda Pública
        </Link>
      </div>
    );
  }

  return (
    <div className="flex flex-col lg:flex-row gap-8 items-start">
      {/* Sidebar Navigation */}
      <aside className="w-full lg:w-64 bg-white rounded-3xl shadow-sm border border-slate-200 p-4 shrink-0 lg:sticky lg:top-24">
        <div className="px-3 py-2 mb-3 border-b border-slate-100 flex items-center justify-between">
          <div>
            <span className="text-[10px] font-bold uppercase tracking-wider text-slate-400 block">
              Painel de Gestão
            </span>
            <span className="text-xs font-bold text-slate-800 truncate block max-w-[140px]">
              {user?.name}
            </span>
          </div>
          <span className="text-[10px] font-bold px-2 py-0.5 rounded-full bg-gold-100 text-gold-800 uppercase">
            {user?.role}
          </span>
        </div>

        <nav className="space-y-1">
          {primary.map((item) => {
            const Icon = item.icon;
            const active = isActive(item.path);
            return (
              <Link
                key={item.path}
                to={item.path}
                className={`flex items-center justify-between px-3.5 py-2.5 rounded-2xl text-xs font-semibold transition ${
                  active
                    ? 'bg-slate-900 text-white shadow-sm'
                    : 'text-slate-600 hover:text-slate-900 hover:bg-slate-100'
                }`}
              >
                <div className="flex items-center gap-2.5">
                  <Icon className={`w-4 h-4 ${active ? 'text-gold-400' : 'text-slate-500'}`} />
                  <span>{item.label}</span>
                </div>
                {item.badge !== undefined && (
                  <span className="bg-rose-500 text-white text-[10px] font-bold px-2 py-0.5 rounded-full animate-bounce">
                    {item.badge}
                  </span>
                )}
              </Link>
            );
          })}
          <details open={secondary.some(item => isActive(item.path))}>
            <summary className="cursor-pointer rounded-xl px-3 py-2.5 text-xs font-semibold text-slate-600">Mais opções</summary>
          {secondary.map((item) => {
            const Icon = item.icon;
            const active = isActive(item.path);
            return (
              <Link
                key={item.path}
                to={item.path}
                className={`flex items-center justify-between px-3.5 py-2.5 rounded-2xl text-xs font-semibold transition ${
                  active
                    ? 'bg-slate-900 text-white shadow-sm'
                    : 'text-slate-600 hover:text-slate-900 hover:bg-slate-100'
                }`}
              >
                <div className="flex items-center gap-2.5">
                  <Icon className={`w-4 h-4 ${active ? 'text-gold-400' : 'text-slate-500'}`} />
                  <span>{item.label}</span>
                </div>
                {item.badge !== undefined && (
                  <span className="bg-rose-500 text-white text-[10px] font-bold px-2 py-0.5 rounded-full animate-bounce">
                    {item.badge}
                  </span>
                )}
              </Link>
            );
          })}
          </details>
        </nav>
      </aside>

      {/* Main Administrative View */}
      <main className="flex-1 w-full min-w-0">
        <Outlet />
      </main>
    </div>
  );
};

