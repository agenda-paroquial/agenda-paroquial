import React, { useState, useEffect } from 'react';
import { Clock, CheckCircle2, AlertCircle, Calendar, MapPin, Users } from 'lucide-react';
import { format, parseISO } from 'date-fns';
import { ptBR } from 'date-fns/locale';
import { api } from '../../services/api';
import { SpaceWaitlist } from '../../types';
import { useToast } from '../../contexts/ToastContext';

export const WaitlistPage: React.FC = () => {
  const { showToast } = useToast();
  const [waitlist, setWaitlist] = useState<SpaceWaitlist[]>([]);
  const [loading, setLoading] = useState(true);

  const loadWaitlist = async () => {
    try {
      const data = await api.getWaitlist();
      setWaitlist(data);
    } catch (err: any) {
      showToast('Erro ao listar fila de espera: ' + err.message, 'error');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadWaitlist();
  }, []);

  const handleConfirmSlot = async (id: string) => {
    try {
      const res = await api.confirmWaitlist(id);
      showToast(res.message, 'success');
      loadWaitlist();
    } catch (err: any) {
      showToast('Erro ao confirmar horário: ' + err.message, 'error');
    }
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-slate-900 tracking-tight">Fila de Espera de Espaços</h1>
        <p className="text-xs text-slate-500 mt-0.5">
          Gestão e acompanhamento das solicitações concorrentes para espaços físicos paroquiais.
        </p>
      </div>

      <div className="bg-white rounded-3xl shadow-sm border border-slate-200 overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead className="bg-slate-50 border-b border-slate-200 text-slate-500 font-bold uppercase tracking-wider">
              <tr>
                <th className="py-3.5 px-4">Espaço Solicitado</th>
                <th className="py-3.5 px-4">Horário Pretendido</th>
                <th className="py-3.5 px-4">Finalidade & Interessado</th>
                <th className="py-3.5 px-4">Status na Fila</th>
                <th className="py-3.5 px-4">Prazo de Confirmação</th>
                <th className="py-3.5 px-4 text-right">Ação</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100 text-slate-700">
              {waitlist.length === 0 ? (
                <tr>
                  <td colSpan={6} className="py-12 text-center text-slate-400">
                    Nenhum registro na fila de espera no momento.
                  </td>
                </tr>
              ) : (
                waitlist.map((w) => (
                  <tr key={w.id} className="hover:bg-slate-50/80 transition">
                    <td className="py-3.5 px-4 font-semibold text-slate-900">
                      {w.space_name}
                    </td>
                    <td className="py-3.5 px-4 font-medium">
                      {format(parseISO(w.start_time), "dd/MM/yyyy HH:mm", { locale: ptBR })} às{' '}
                      {format(parseISO(w.end_time), 'HH:mm')}
                    </td>
                    <td className="py-3.5 px-4">
                      <span className="block font-medium text-slate-900">{w.purpose}</span>
                      <span className="text-[10px] text-slate-500">Por: {w.requester_name}</span>
                    </td>
                    <td className="py-3.5 px-4">
                      <span
                        className={`inline-block px-2.5 py-0.5 rounded-full font-bold uppercase text-[10px] ${
                          w.status === 'notified'
                            ? 'bg-amber-100 text-amber-800 animate-pulse'
                            : w.status === 'accepted'
                            ? 'bg-emerald-100 text-emerald-800'
                            : w.status === 'expired'
                            ? 'bg-slate-200 text-slate-600'
                            : 'bg-blue-100 text-blue-800'
                        }`}
                      >
                        {w.status === 'notified' ? 'Horário Disponível!' : w.status}
                      </span>
                    </td>
                    <td className="py-3.5 px-4 text-slate-500">
                      {w.expires_at ? (
                        <span className="font-semibold text-amber-700">
                          Expira em {format(parseISO(w.expires_at), "dd/MM 'às' HH:mm")}
                        </span>
                      ) : (
                        '—'
                      )}
                    </td>
                    <td className="py-3.5 px-4 text-right">
                      {w.status === 'notified' && (
                        <button
                          onClick={() => handleConfirmSlot(w.id)}
                          className="bg-emerald-600 hover:bg-emerald-700 text-white font-bold px-3 py-1.5 rounded-xl text-xs shadow-sm transition"
                        >
                          Confirmar Horário
                        </button>
                      )}
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
};

