import React, { useState, useEffect } from 'react';
import { Settings, Shield, UserCheck, Palette, Save } from 'lucide-react';
import { api } from '../../services/api';
import { User, SystemSetting } from '../../types';
import { useToast } from '../../contexts/ToastContext';

export const SettingsPage: React.FC = () => {
  const { showToast } = useToast();
  const [users, setUsers] = useState<User[]>([]);
  const [settings, setSettings] = useState<SystemSetting[]>([]);

  // Config fields
  const [maxAdmins, setMaxAdmins] = useState('2');
  const [waitlistHours, setWaitlistHours] = useState('24');
  const [savingSettings, setSavingSettings] = useState(false);

  const loadData = async () => {
    try {
      const [uList, sList] = await Promise.all([
        api.getUsers(),
        api.getSettings(),
      ]);
      setUsers(uList);
      setSettings(sList);

      const maxAdm = sList.find((s) => s.key === 'max_admins');
      if (maxAdm) setMaxAdmins(String(maxAdm.value));

      const wHours = sList.find((s) => s.key === 'waitlist_confirmation_hours');
      if (wHours) setWaitlistHours(String(wHours.value));
    } catch (err: any) {
      showToast('Erro ao carregar configurações: ' + err.message, 'error');
    }
  };

  useEffect(() => {
    loadData();
  }, []);

  const handleUpdateRole = async (userId: string, newRole: string) => {
    try {
      const res = await api.updateUserRole(userId, newRole);
      showToast(res.message, 'success');
      loadData();
    } catch (err: any) {
      showToast(err.message, 'error');
    }
  };

  const handleSaveConfigs = async (e: React.FormEvent) => {
    e.preventDefault();
    setSavingSettings(true);
    try {
      await api.updateSetting('max_admins', parseInt(maxAdmins, 10));
      await api.updateSetting('waitlist_confirmation_hours', parseInt(waitlistHours, 10));
      showToast('Configurações globais atualizadas com sucesso!', 'success');
      loadData();
    } catch (err: any) {
      showToast('Erro ao salvar configurações: ' + err.message, 'error');
    } finally {
      setSavingSettings(false);
    }
  };

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-2xl font-bold text-slate-900 tracking-tight">
          Configurações Gerais & Permissões
        </h1>
        <p className="text-xs text-slate-500 mt-0.5">
          Controle de limites administrativos, prazos de fila de espera e gestão de papéis de usuários.
        </p>
      </div>

      {/* Global Limits Form */}
      <div className="bg-white rounded-3xl p-6 shadow-sm border border-slate-200 space-y-4">
        <h3 className="text-sm font-bold text-slate-900 flex items-center gap-2">
          <Settings className="w-4 h-4 text-gold-600" />
          Parâmetros do Sistema
        </h3>

        <form onSubmit={handleSaveConfigs} className="grid grid-cols-1 sm:grid-cols-2 gap-4 text-xs">
          <div>
            <label className="font-semibold text-slate-700 block mb-1">
              Limite Máximo de Administradores Gerais (Pároco + Coordenação)
            </label>
            <input
              type="number"
              min="1"
              max="10"
              required
              value={maxAdmins}
              onChange={(e) => setMaxAdmins(e.target.value)}
              className="w-full p-2.5 rounded-xl border border-slate-200"
            />
            <span className="text-[10px] text-slate-400 block mt-1">
              Impede que mais usuários sejam promovidos a Administrador Geral além do limite fixado.
            </span>
          </div>

          <div>
            <label className="font-semibold text-slate-700 block mb-1">
              Prazo para Confirmação na Fila de Espera (Horas)
            </label>
            <input
              type="number"
              min="1"
              max="72"
              required
              value={waitlistHours}
              onChange={(e) => setWaitlistHours(e.target.value)}
              className="w-full p-2.5 rounded-xl border border-slate-200"
            />
            <span className="text-[10px] text-slate-400 block mt-1">
              Tempo concedido para o interessado aceitar a vaga após o cancelamento de uma reserva.
            </span>
          </div>

          <div className="sm:col-span-2 flex justify-end">
            <button
              type="submit"
              disabled={savingSettings}
              className="inline-flex items-center gap-2 bg-slate-900 hover:bg-slate-800 text-white font-bold px-5 py-2.5 rounded-xl text-xs transition shadow-sm"
            >
              <Save className="w-4 h-4 text-gold-400" />
              Salvar Parâmetros
            </button>
          </div>
        </form>
      </div>

      {/* Users and Roles Management Table */}
      <div className="bg-white rounded-3xl p-6 shadow-sm border border-slate-200 space-y-4">
        <h3 className="text-sm font-bold text-slate-900 flex items-center gap-2">
          <Shield className="w-4 h-4 text-blue-600" />
          Gestão de Permissões de Usuários
        </h3>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead className="bg-slate-50 border-b border-slate-200 text-slate-500 font-bold uppercase tracking-wider">
              <tr>
                <th className="py-3 px-4">Nome e E-mail</th>
                <th className="py-3 px-4">Papel Atual</th>
                <th className="py-3 px-4 text-right">Alterar Perfil</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100 text-slate-700">
              {users.map((u) => (
                <tr key={u.id} className="hover:bg-slate-50 transition">
                  <td className="py-3 px-4">
                    <span className="font-bold text-slate-900 block">{u.name}</span>
                    <span className="text-[11px] text-slate-500">{u.email}</span>
                  </td>
                  <td className="py-3 px-4">
                    <span
                      className={`inline-block px-2.5 py-0.5 rounded-full font-bold uppercase text-[10px] ${
                        u.role === 'admin'
                          ? 'bg-gold-100 text-gold-900'
                          : u.role === 'coordinator'
                          ? 'bg-blue-100 text-blue-900'
                          : u.role === 'substitute'
                          ? 'bg-purple-100 text-purple-900'
                          : 'bg-slate-100 text-slate-700'
                      }`}
                    >
                      {u.role}
                    </span>
                  </td>
                  <td className="py-3 px-4 text-right">
                    <select
                      value={u.role}
                      onChange={(e) => handleUpdateRole(u.id, e.target.value)}
                      className="p-1.5 rounded-xl border border-slate-200 bg-white font-medium text-xs"
                    >
                      <option value="admin">Administrador Geral</option>
                      <option value="coordinator">Coordenador de Pastoral</option>
                      <option value="substitute">Suplente de Pastoral</option>
                      <option value="common_user">Usuário Comum</option>
                    </select>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
};

