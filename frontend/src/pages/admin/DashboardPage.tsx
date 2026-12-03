import React, { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import {
  Calendar,
  CheckSquare,
  BookmarkCheck,
  Users,
  UserCheck,
  Clock,
  ArrowRight,
  PlusCircle,
  Share2,
} from 'lucide-react';
import { api } from '../../services/api';
import { DashboardMetrics, Event } from '../../types';
import { useAuth } from '../../contexts/AuthContext';
import { format, parseISO } from 'date-fns';
import { ptBR } from 'date-fns/locale';

export const DashboardPage: React.FC = () => {
  const { isAdmin } = useAuth();
  const [metrics, setMetrics] = useState<DashboardMetrics | null>(null);
  const [pendingApprovals, setPendingApprovals] = useState<Event[]>([]);
  const [recentEvents, setRecentEvents] = useState<Event[]>([]);

  useEffect(() => {
    api.getDashboardMetrics()
      .then(setMetrics)
      .catch(() => {});

    api.getAdminEvents()
      .then((evs) => setRecentEvents(evs.slice(0, 5)))
      .catch(() => {});

    if (isAdmin) {
      api.getPendingApprovals()
        .then(setPendingApprovals)
        .catch(() => {});
    }
  }, [isAdmin]);

  const cards = [
    {
      label: 'Eventos Futuros',
      value: metrics?.upcoming_events_count ?? '-',
      icon: Calendar,
      color: 'bg-blue-50 text-blue-600 border-blue-200',
      link: '/admin/eventos',
    },
    {
      label: 'Aprovações Pendentes',
      value: metrics?.pending_approvals_count ?? '-',
      icon: CheckSquare,
      color: 'bg-amber-50 text-amber-600 border-amber-200',
      link: '/admin/aprovacoes',
      highlight: (metrics?.pending_approvals_count ?? 0) > 0,
    },
    {
      label: 'Reservas Pendentes',
      value: metrics?.pending_reservations_count ?? '-',
      icon: BookmarkCheck,
      color: 'bg-purple-50 text-purple-600 border-purple-200',
      link: '/admin/reservas',
    },
    {
      label: 'Pastorais Ativas',
      value: metrics?.active_pastorals_count ?? '-',
      icon: Users,
      color: 'bg-emerald-50 text-emerald-600 border-emerald-200',
      link: '/admin/pastorais',
    },
    {
      label: 'Participantes Cadastrados',
      value: metrics?.total_participants_count ?? '-',
      icon: UserCheck,
      color: 'bg-indigo-50 text-indigo-600 border-indigo-200',
      link: '/admin/pessoas',
    },
    {
      label: 'Fila de Espera Ativa',
      value: metrics?.waitlist_count ?? '-',
      icon: Clock,
      color: 'bg-rose-50 text-rose-600 border-rose-200',
      link: '/admin/fila-espera',
    },
  ];

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-2xl font-bold text-slate-900 tracking-tight">Dashboard Paroquial</h1>
        <p className="text-xs text-slate-500 mt-0.5">
          Visão geral de atividades, aprovações de eventos e ocupação de espaços.
        </p>
      </div>

      {/* KPI Cards Grid */}
      <div className="grid grid-cols-2 sm:grid-cols-3 gap-4">
        {cards.map((card, i) => {
          const Icon = card.icon;
          return (
            <Link
              key={i}
              to={card.link}
              className={`p-5 rounded-3xl border bg-white shadow-sm hover:shadow-md transition flex flex-col justify-between ${
                card.highlight ? 'ring-2 ring-amber-500/50' : ''
              }`}
            >
              <div className="flex items-center justify-between mb-3">
                <span className="text-xs font-semibold text-slate-500 uppercase tracking-wider">
                  {card.label}
                </span>
                <div className={`p-2.5 rounded-2xl ${card.color}`}>
                  <Icon className="w-5 h-5" />
                </div>
              </div>
              <div className="flex items-baseline justify-between">
                <span className="text-3xl font-extrabold text-slate-900">{card.value}</span>
                <ArrowRight className="w-4 h-4 text-slate-300" />
              </div>
            </Link>
          );
        })}
      </div>

      {/* Action Shortcut Banner */}
      <div className="bg-gradient-to-r from-slate-900 via-slate-800 to-slate-900 text-white p-6 rounded-3xl shadow-sm flex flex-col sm:flex-row items-center justify-between gap-4">
        <div>
          <h3 className="font-bold text-base text-white">Precisa agendar uma atividade?</h3>
          <p className="text-xs text-slate-300 mt-0.5">
            Cadastre reuniões com confirmação imediata ou solicite eventos especiais para aprovação.
          </p>
        </div>
        <div className="flex items-center gap-3 w-full sm:w-auto">
          <Link
            to="/admin/eventos"
            className="flex-1 sm:flex-none inline-flex items-center justify-center gap-2 bg-gold-500 hover:bg-gold-400 text-slate-950 font-bold px-4 py-2.5 rounded-xl text-xs transition"
          >
            <PlusCircle className="w-4 h-4" />
            Novo Evento
          </Link>
          <Link
            to="/admin/reservas"
            className="flex-1 sm:flex-none inline-flex items-center justify-center gap-2 bg-slate-800 hover:bg-slate-700 text-white font-semibold px-4 py-2.5 rounded-xl text-xs border border-slate-700 transition"
          >
            <BookmarkCheck className="w-4 h-4 text-gold-400" />
            Reservar Espaço
          </Link>
        </div>
      </div>

      {/* Two Columns: Pending Approvals & Recent Events */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Pending Approvals (For Admins) */}
        {isAdmin && (
          <div className="bg-white p-6 rounded-3xl border border-slate-200 shadow-sm space-y-4">
            <div className="flex items-center justify-between">
              <h3 className="font-bold text-sm text-slate-900 flex items-center gap-2">
                <CheckSquare className="w-4 h-4 text-amber-500" />
                Aprovações Pendentes ({pendingApprovals.length})
              </h3>
              <Link to="/admin/aprovacoes" className="text-xs font-semibold text-gold-600 hover:text-gold-700">
                Ver todas
              </Link>
            </div>

            {pendingApprovals.length === 0 ? (
              <p className="text-xs text-slate-400 py-6 text-center">Nenhum evento aguardando aprovação no momento.</p>
            ) : (
              <div className="space-y-3">
                {pendingApprovals.slice(0, 3).map((ev) => (
                  <div key={ev.id} className="p-3.5 bg-slate-50 rounded-2xl border border-slate-200/80 flex items-center justify-between gap-3">
                    <div>
                      <span className="font-bold text-xs text-slate-900 block">{ev.title}</span>
                      <span className="text-[11px] text-slate-500">
                        {ev.community_name} • {ev.event_type_name}
                      </span>
                    </div>
                    <Link
                      to="/admin/aprovacoes"
                      className="shrink-0 bg-slate-900 hover:bg-slate-800 text-white text-[11px] font-semibold px-3 py-1.5 rounded-xl transition"
                    >
                      Avaliar
                    </Link>
                  </div>
                ))}
              </div>
            )}
          </div>
        )}

        {/* Recent Events List */}
        <div className="bg-white p-6 rounded-3xl border border-slate-200 shadow-sm space-y-4">
          <div className="flex items-center justify-between">
            <h3 className="font-bold text-sm text-slate-900 flex items-center gap-2">
              <Calendar className="w-4 h-4 text-blue-500" />
              Próximos Eventos Cadastrados
            </h3>
            <Link to="/admin/eventos" className="text-xs font-semibold text-blue-600 hover:text-blue-700">
              Gerenciar
            </Link>
          </div>

          <div className="space-y-3">
            {recentEvents.map((ev) => (
              <div key={ev.id} className="p-3.5 bg-slate-50 rounded-2xl border border-slate-200/80 flex items-center justify-between gap-3">
                <div>
                  <span className="font-bold text-xs text-slate-900 block">{ev.title}</span>
                  <span className="text-[11px] text-slate-500 flex items-center gap-1.5 mt-0.5">
                    <Clock className="w-3 h-3 text-gold-500" />
                    {format(parseISO(ev.start_date), "dd/MM/yyyy 'às' HH:mm", { locale: ptBR })}
                  </span>
                </div>
                <span
                  className={`text-[10px] font-bold px-2.5 py-0.5 rounded-full uppercase ${
                    ev.status === 'approved'
                      ? 'bg-emerald-100 text-emerald-800'
                      : ev.status === 'pending_approval'
                      ? 'bg-amber-100 text-amber-800'
                      : 'bg-slate-200 text-slate-700'
                  }`}
                >
                  {ev.status}
                </span>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
};

