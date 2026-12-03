import React, { useState, useEffect } from 'react';
import { History, Search, ShieldCheck, Filter, Eye, X } from 'lucide-react';
import { format, parseISO } from 'date-fns';
import { ptBR } from 'date-fns/locale';
import { api } from '../../services/api';
import { AuditLog } from '../../types';
import { useToast } from '../../contexts/ToastContext';

export const AuditLogsPage: React.FC = () => {
  const { showToast } = useToast();
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [total, setTotal] = useState(0);
  const [actionFilter, setActionFilter] = useState('');
  const [entityFilter, setEntityFilter] = useState('');
  const [selectedLog, setSelectedLog] = useState<AuditLog | null>(null);

  const loadLogs = async () => {
    try {
      const res = await api.getAuditLogs({
        action: actionFilter || undefined,
        entity_name: entityFilter || undefined,
        limit: 50,
      });
      setLogs(res.data);
      setTotal(res.total);
    } catch (err: any) {
      showToast('Erro ao carregar auditoria: ' + err.message, 'error');
    }
  };

  useEffect(() => {
    loadLogs();
  }, [actionFilter, entityFilter]);

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-slate-900 tracking-tight">
            Histórico de Ações (Auditoria Imutável)
          </h1>
          <p className="text-xs text-slate-500 mt-0.5">
            Rastreabilidade de todas as alterações, aprovações, promoções e cadastros no sistema.
          </p>
        </div>

        <div className="inline-flex items-center gap-1.5 bg-emerald-50 text-emerald-800 border border-emerald-200 px-3 py-1.5 rounded-2xl text-xs font-semibold">
          <ShieldCheck className="w-4 h-4 text-emerald-600" />
          Registros Gravados e Protegidos
        </div>
      </div>

      {/* Filter Bar */}
      <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 bg-white p-3 rounded-2xl border border-slate-200 text-xs">
        <div>
          <label className="font-semibold text-slate-600 block mb-1">Filtrar por Operação:</label>
          <select
            value={actionFilter}
            onChange={(e) => setActionFilter(e.target.value)}
            className="w-full p-2 rounded-xl border border-slate-200 bg-white"
          >
            <option value="">Todas as Operações</option>
            <option value="INSERT">Inclusão (INSERT)</option>
            <option value="UPDATE">Alteração (UPDATE)</option>
            <option value="DELETE">Exclusão (DELETE)</option>
            <option value="APPROVE_EVENT">Aprovação de Evento</option>
            <option value="REJECT_EVENT">Rejeição de Evento</option>
            <option value="REQUEST_CORRECTION">Correção Solicitada</option>
            <option value="RESERVE_SPACE">Reserva de Espaço</option>
            <option value="CANCEL_RESERVATION">Cancelamento de Reserva</option>
            <option value="PROMOTE_USER">Promoção de Usuário</option>
            <option value="DEMOTE_USER">Rebaixamento de Usuário</option>
            <option value="SOCIAL_PUBLISH">Publicação em Redes Sociais</option>
            <option value="CONFIG_CHANGE">Alteração de Configuração</option>
          </select>
        </div>

        <div>
          <label className="font-semibold text-slate-600 block mb-1">Filtrar por Entidade / Módulo:</label>
          <select
            value={entityFilter}
            onChange={(e) => setEntityFilter(e.target.value)}
            className="w-full p-2 rounded-xl border border-slate-200 bg-white"
          >
            <option value="">Todas as Entidades</option>
            <option value="events">Eventos</option>
            <option value="space_reservations">Reservas de Espaço</option>
            <option value="space_waitlist">Fila de Espera</option>
            <option value="people">Pessoas (Cadastro Único)</option>
            <option value="pastorals">Pastorais</option>
            <option value="communities">Comunidades</option>
            <option value="users">Usuários e Permissões</option>
            <option value="social_publications">Redes Sociais</option>
          </select>
        </div>
      </div>

      {/* Audit Log Table */}
      <div className="bg-white rounded-3xl shadow-sm border border-slate-200 overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead className="bg-slate-50 border-b border-slate-200 text-slate-500 font-bold uppercase tracking-wider">
              <tr>
                <th className="py-3 px-4">Data e Hora</th>
                <th className="py-3 px-4">Usuário</th>
                <th className="py-3 px-4">Operação</th>
                <th className="py-3 px-4">Entidade</th>
                <th className="py-3 px-4">Detalhes</th>
                <th className="py-3 px-4 text-right">Inspeção</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100 text-slate-700">
              {logs.map((l) => (
                <tr key={l.id} className="hover:bg-slate-50 transition">
                  <td className="py-3 px-4 whitespace-nowrap font-medium text-slate-900">
                    {format(parseISO(l.created_at), "dd/MM/yyyy HH:mm:ss", { locale: ptBR })}
                  </td>
                  <td className="py-3 px-4 text-slate-800 font-semibold">{l.user_email || 'Sistema'}</td>
                  <td className="py-3 px-4">
                    <span className="inline-block px-2 py-0.5 rounded-full text-[10px] font-bold uppercase bg-slate-100 text-slate-800 border border-slate-200">
                      {l.action}
                    </span>
                  </td>
                  <td className="py-3 px-4 font-mono text-[11px] text-slate-600">{l.entity_name}</td>
                  <td className="py-3 px-4 max-w-xs truncate">{l.details || '—'}</td>
                  <td className="py-3 px-4 text-right">
                    <button
                      onClick={() => setSelectedLog(l)}
                      className="p-1.5 rounded-lg text-slate-500 hover:text-slate-900 hover:bg-slate-100 transition"
                      title="Ver detalhes dos dados alterados"
                    >
                      <Eye className="w-4 h-4" />
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      {/* Audit Detail Modal (Diff Inspector) */}
      {selectedLog && (
        <div className="fixed inset-0 z-50 bg-slate-950/70 backdrop-blur-sm flex items-center justify-center p-4">
          <div className="bg-white rounded-3xl max-w-2xl w-full p-6 sm:p-8 shadow-2xl border border-slate-200 space-y-4 text-xs">
            <div className="flex items-center justify-between pb-3 border-b border-slate-100">
              <h3 className="text-base font-bold text-slate-900">
                Auditoria #{selectedLog.id.slice(0, 8)}
              </h3>
              <button onClick={() => setSelectedLog(null)} className="text-slate-400 hover:text-slate-600">
                <X className="w-5 h-5" />
              </button>
            </div>

            <div className="grid grid-cols-2 gap-4 bg-slate-50 p-3.5 rounded-2xl">
              <div>
                <span className="font-semibold text-slate-500 block">Usuário:</span>
                <span className="text-slate-900 font-bold">{selectedLog.user_email || 'Sistema'}</span>
              </div>
              <div>
                <span className="font-semibold text-slate-500 block">Endereço IP:</span>
                <span className="text-slate-900">{selectedLog.ip_address || 'Localhost'}</span>
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <span className="font-semibold text-slate-600 block mb-1">Valores Anteriores:</span>
                <pre className="bg-slate-900 text-slate-200 p-3 rounded-2xl text-[11px] overflow-x-auto max-h-48 font-mono">
                  {selectedLog.old_values ? JSON.stringify(selectedLog.old_values, null, 2) : 'Nenhum'}
                </pre>
              </div>

              <div>
                <span className="font-semibold text-slate-600 block mb-1">Novos Valores:</span>
                <pre className="bg-slate-900 text-emerald-400 p-3 rounded-2xl text-[11px] overflow-x-auto max-h-48 font-mono">
                  {selectedLog.new_values ? JSON.stringify(selectedLog.new_values, null, 2) : 'Nenhum'}
                </pre>
              </div>
            </div>

            <div className="flex justify-end pt-2">
              <button
                onClick={() => setSelectedLog(null)}
                className="px-5 py-2 rounded-xl font-bold bg-slate-900 text-white"
              >
                Fechar
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

