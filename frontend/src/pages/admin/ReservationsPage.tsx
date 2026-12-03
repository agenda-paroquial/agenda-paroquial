import React, { useState, useEffect } from 'react';
import {
  BookmarkCheck,
  PlusCircle,
  XCircle,
  Clock,
  MapPin,
  Users,
  AlertTriangle,
  CheckCircle2,
  Calendar,
  X,
} from 'lucide-react';
import { format, parseISO } from 'date-fns';
import { ptBR } from 'date-fns/locale';
import { api } from '../../services/api';
import { SpaceReservation, Space, Pastoral, Event } from '../../types';
import { useToast } from '../../contexts/ToastContext';

export const ReservationsPage: React.FC = () => {
  const { showToast } = useToast();
  const [reservations, setReservations] = useState<SpaceReservation[]>([]);
  const [spaces, setSpaces] = useState<Space[]>([]);
  const [pastorals, setPastorals] = useState<Pastoral[]>([]);
  const [events, setEvents] = useState<Event[]>([]);

  const [selectedSpaceFilter, setSelectedSpaceFilter] = useState('');
  const [modalOpen, setModalOpen] = useState(false);
  const [conflictModalOpen, setConflictModalOpen] = useState(false);
  const [conflictMessage, setConflictMessage] = useState('');

  // New reservation form state
  const [formData, setFormData] = useState({
    space_id: '',
    start_time: '',
    end_time: '',
    pastoral_id: '',
    event_id: '',
    purpose: '',
  });

  const loadData = async () => {
    try {
      const [resList, spaceList, pastList, evList] = await Promise.all([
        api.getReservations(selectedSpaceFilter || undefined),
        api.getPublicSpaces(),
        api.getPastorals(),
        api.getAdminEvents(),
      ]);
      setReservations(resList);
      setSpaces(spaceList);
      setPastorals(pastList);
      setEvents(evList);
    } catch (err: any) {
      showToast('Erro ao carregar reservas: ' + err.message, 'error');
    }
  };

  useEffect(() => {
    loadData();
  }, [selectedSpaceFilter]);

  const handleOpenNew = () => {
    setFormData({
      space_id: spaces.find((s) => s.allows_reservation)?.id || '',
      start_time: new Date(Date.now() + 86400000).toISOString().slice(0, 16),
      end_time: new Date(Date.now() + 86400000 + 7200000).toISOString().slice(0, 16),
      pastoral_id: '',
      event_id: '',
      purpose: '',
    });
    setModalOpen(true);
  };

  const handleCreateReservation = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await api.createReservation({
        space_id: formData.space_id,
        start_time: new Date(formData.start_time).toISOString(),
        end_time: new Date(formData.end_time).toISOString(),
        pastoral_id: formData.pastoral_id || undefined,
        event_id: formData.event_id || undefined,
        purpose: formData.purpose,
      });

      showToast('Solicitação de reserva registrada com sucesso!', 'success');
      setModalOpen(false);
      loadData();
    } catch (err: any) {
      if (err.message.includes('CONFLITO_HORARIO')) {
        setConflictMessage(err.message);
        setConflictModalOpen(true);
      } else {
        showToast(err.message, 'error');
      }
    }
  };

  const handleEnterWaitlist = async () => {
    try {
      await api.addToWaitlist({
        space_id: formData.space_id,
        start_time: new Date(formData.start_time).toISOString(),
        end_time: new Date(formData.end_time).toISOString(),
        pastoral_id: formData.pastoral_id || undefined,
        event_id: formData.event_id || undefined,
        purpose: formData.purpose,
      });
      showToast('Você entrou na Fila de Espera com sucesso!', 'success');
      setConflictModalOpen(false);
      setModalOpen(false);
    } catch (err: any) {
      showToast('Erro ao entrar na fila de espera: ' + err.message, 'error');
    }
  };

  const handleCancel = async (id: string) => {
    if (!confirm('Deseja realmente cancelar esta reserva?')) return;
    try {
      const res = await api.cancelReservation(id);
      showToast(res.message, 'success');
      if (res.promoted_waitlist) {
        showToast('O primeiro interessado da fila de espera foi notificado!', 'info');
      }
      loadData();
    } catch (err: any) {
      showToast('Erro ao cancelar: ' + err.message, 'error');
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-slate-900 tracking-tight">Espaços e Reservas</h1>
          <p className="text-xs text-slate-500 mt-0.5">
            Reuniões são confirmadas automaticamente se livre; eventos especiais aguardam aprovação.
          </p>
        </div>

        <button
          onClick={handleOpenNew}
          className="inline-flex items-center gap-2 bg-slate-900 hover:bg-slate-800 text-white font-semibold px-4 py-2.5 rounded-2xl text-xs shadow-sm transition"
        >
          <PlusCircle className="w-4 h-4 text-gold-400" />
          Solicitar Reserva
        </button>
      </div>

      {/* Filter by Space */}
      <div className="flex items-center gap-3 bg-white p-3 rounded-2xl border border-slate-200 text-xs">
        <label className="font-semibold text-slate-600">Filtrar por Espaço:</label>
        <select
          value={selectedSpaceFilter}
          onChange={(e) => setSelectedSpaceFilter(e.target.value)}
          className="p-1.5 rounded-xl border border-slate-200 bg-white"
        >
          <option value="">Todos os Espaços</option>
          {spaces.map((s) => (
            <option key={s.id} value={s.id}>
              {s.name} ({s.community_name})
            </option>
          ))}
        </select>
      </div>

      {/* Reservations Table */}
      <div className="bg-white rounded-3xl shadow-sm border border-slate-200 overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead className="bg-slate-50 border-b border-slate-200 text-slate-500 font-bold uppercase tracking-wider">
              <tr>
                <th className="py-3.5 px-4">Espaço Físico</th>
                <th className="py-3.5 px-4">Período Reservado</th>
                <th className="py-3.5 px-4">Finalidade & Solicitante</th>
                <th className="py-3.5 px-4">Situação</th>
                <th className="py-3.5 px-4 text-right">Ação</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100 text-slate-700">
              {reservations.map((r) => (
                <tr key={r.id} className="hover:bg-slate-50/80 transition">
                  <td className="py-3.5 px-4 font-semibold text-slate-900">
                    <span className="block">{r.space_name}</span>
                  </td>
                  <td className="py-3.5 px-4">
                    <span className="block font-medium">
                      {format(parseISO(r.start_time), "dd/MM/yyyy, HH:mm", { locale: ptBR })} até{' '}
                      {format(parseISO(r.end_time), 'HH:mm')}
                    </span>
                  </td>
                  <td className="py-3.5 px-4">
                    <span className="block font-medium text-slate-900">{r.purpose}</span>
                    <span className="text-[10px] text-slate-500">
                      Por: {r.requester_name} {r.pastoral_name ? `(${r.pastoral_name})` : ''}
                    </span>
                  </td>
                  <td className="py-3.5 px-4">
                    <span
                      className={`inline-block px-2.5 py-0.5 rounded-full font-bold uppercase text-[10px] ${
                        r.status === 'confirmed'
                          ? 'bg-emerald-100 text-emerald-800'
                          : r.status === 'pending_approval'
                          ? 'bg-amber-100 text-amber-800'
                          : 'bg-rose-100 text-rose-800'
                      }`}
                    >
                      {r.status}
                    </span>
                  </td>
                  <td className="py-3.5 px-4 text-right">
                    {r.status !== 'cancelled' && (
                      <button
                        onClick={() => handleCancel(r.id)}
                        className="text-rose-600 hover:text-rose-800 text-xs font-semibold"
                      >
                        Cancelar
                      </button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      {/* New Reservation Modal */}
      {modalOpen && (
        <div className="fixed inset-0 z-50 bg-slate-950/70 backdrop-blur-sm flex items-center justify-center p-4">
          <div className="bg-white rounded-3xl max-w-lg w-full p-6 sm:p-8 shadow-2xl border border-slate-200 space-y-4">
            <div className="flex items-center justify-between pb-3 border-b border-slate-100">
              <h3 className="text-base font-bold text-slate-900">Solicitar Reserva de Espaço</h3>
              <button onClick={() => setModalOpen(false)} className="text-slate-400 hover:text-slate-600">
                <X className="w-5 h-5" />
              </button>
            </div>

            <form onSubmit={handleCreateReservation} className="space-y-4 text-xs">
              <div>
                <label className="font-semibold text-slate-700 block mb-1">Espaço Físico *</label>
                <select
                  required
                  value={formData.space_id}
                  onChange={(e) => setFormData({ ...formData, space_id: e.target.value })}
                  className="w-full p-2.5 rounded-xl border border-slate-200 bg-white"
                >
                  {spaces
                    .filter((s) => s.allows_reservation)
                    .map((s) => (
                      <option key={s.id} value={s.id}>
                        {s.name} ({s.community_name}) — Cap: {s.capacity} pessoas
                      </option>
                    ))}
                </select>
              </div>

              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="font-semibold text-slate-700 block mb-1">Início *</label>
                  <input
                    type="datetime-local"
                    required
                    value={formData.start_time}
                    onChange={(e) => setFormData({ ...formData, start_time: e.target.value })}
                    className="w-full p-2.5 rounded-xl border border-slate-200"
                  />
                </div>
                <div>
                  <label className="font-semibold text-slate-700 block mb-1">Término *</label>
                  <input
                    type="datetime-local"
                    required
                    value={formData.end_time}
                    onChange={(e) => setFormData({ ...formData, end_time: e.target.value })}
                    className="w-full p-2.5 rounded-xl border border-slate-200"
                  />
                </div>
              </div>

              <div>
                <label className="font-semibold text-slate-700 block mb-1">Pastoral Solicitante</label>
                <select
                  value={formData.pastoral_id}
                  onChange={(e) => setFormData({ ...formData, pastoral_id: e.target.value })}
                  className="w-full p-2.5 rounded-xl border border-slate-200 bg-white"
                >
                  <option value="">Uso Geral da Paróquia</option>
                  {pastorals.map((p) => (
                    <option key={p.id} value={p.id}>
                      {p.name}
                    </option>
                  ))}
                </select>
              </div>

              <div>
                <label className="font-semibold text-slate-700 block mb-1">Vincular a Evento Cadastrado</label>
                <select
                  value={formData.event_id}
                  onChange={(e) => setFormData({ ...formData, event_id: e.target.value })}
                  className="w-full p-2.5 rounded-xl border border-slate-200 bg-white"
                >
                  <option value="">Nenhum (Reserva Independente)</option>
                  {events.map((ev) => (
                    <option key={ev.id} value={ev.id}>
                      {ev.title} ({ev.event_type_name})
                    </option>
                  ))}
                </select>
              </div>

              <div>
                <label className="font-semibold text-slate-700 block mb-1">Finalidade da Reserva *</label>
                <input
                  type="text"
                  required
                  placeholder="Ex: Reunião ordinária de formação dos noivos"
                  value={formData.purpose}
                  onChange={(e) => setFormData({ ...formData, purpose: e.target.value })}
                  className="w-full p-2.5 rounded-xl border border-slate-200"
                />
              </div>

              <div className="flex justify-end gap-2 pt-3 border-t border-slate-100">
                <button
                  type="button"
                  onClick={() => setModalOpen(false)}
                  className="px-4 py-2 rounded-xl font-semibold text-slate-600 hover:bg-slate-100"
                >
                  Cancelar
                </button>
                <button
                  type="submit"
                  className="px-5 py-2 rounded-xl font-bold bg-slate-900 hover:bg-slate-800 text-white shadow-sm"
                >
                  Confirmar Solicitação
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Conflict Modal with Waitlist Option */}
      {conflictModalOpen && (
        <div className="fixed inset-0 z-50 bg-slate-950/70 backdrop-blur-sm flex items-center justify-center p-4">
          <div className="bg-white rounded-3xl max-w-md w-full p-6 shadow-2xl border border-slate-200 space-y-4">
            <div className="flex items-center gap-3 text-amber-600">
              <AlertTriangle className="w-6 h-6 shrink-0" />
              <h3 className="text-base font-bold text-slate-900">Conflito de Horário</h3>
            </div>

            <p className="text-xs text-slate-600 leading-relaxed">
              {conflictMessage}
            </p>

            <div className="bg-amber-50 p-4 rounded-2xl border border-amber-200 text-xs text-amber-900">
              <p className="font-semibold mb-1">Deseja entrar na fila de espera?</p>
              <p className="text-amber-800 text-[11px]">
                Caso a reserva confirmada seja cancelada, você será notificado com prioridade para confirmar seu interesse.
              </p>
            </div>

            <div className="flex justify-end gap-2 pt-2">
              <button
                onClick={() => setConflictModalOpen(false)}
                className="px-4 py-2 rounded-xl text-xs font-semibold text-slate-600 hover:bg-slate-100"
              >
                Escolher Outro Horário
              </button>
              <button
                onClick={handleEnterWaitlist}
                className="px-5 py-2 rounded-xl text-xs font-bold bg-gold-600 hover:bg-gold-500 text-slate-950 shadow-sm"
              >
                Entrar na Fila de Espera
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

