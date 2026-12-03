import React, { useState, useEffect } from 'react';
import { Share2, Instagram, Facebook, Send, ExternalLink, CheckCircle2, AlertCircle, PlusCircle, X } from 'lucide-react';
import { api } from '../../services/api';
import { Event, Community } from '../../types';
import { useToast } from '../../contexts/ToastContext';

export const SocialMediaPage: React.FC = () => {
  const { showToast } = useToast();
  const [accounts, setAccounts] = useState<any[]>([]);
  const [approvedEvents, setApprovedEvents] = useState<Event[]>([]);
  const [communities, setCommunities] = useState<Community[]>([]);

  // Publish state
  const [selectedEventId, setSelectedEventId] = useState('');
  const [selectedAccountId, setSelectedAccountId] = useState('');
  const [publishing, setPublishing] = useState(false);

  // New account modal
  const [modalOpen, setModalOpen] = useState(false);
  const [formData, setFormData] = useState({
    entity_type: 'community',
    entity_id: '',
    platform: 'instagram',
    account_name: '',
    page_id_or_ig_id: '',
    access_token: '',
  });

  const loadData = async () => {
    try {
      const [accs, evs, comms] = await Promise.all([
        api.getSocialAccounts(),
        api.getAdminEvents('approved'),
        api.getCommunities(),
      ]);
      setAccounts(accs);
      setApprovedEvents(evs);
      setCommunities(comms);
      if (accs.length > 0 && !selectedAccountId) setSelectedAccountId(accs[0].id);
      if (evs.length > 0 && !selectedEventId) setSelectedEventId(evs[0].id);
    } catch (err: any) {
      showToast('Erro ao carregar dados: ' + err.message, 'error');
    }
  };

  useEffect(() => {
    loadData();
  }, []);

  const handlePublish = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedEventId || !selectedAccountId) return;

    setPublishing(true);
    try {
      const res = await api.publishEvent({
        event_id: selectedEventId,
        social_account_id: selectedAccountId,
      });
      showToast(res.message || 'Evento publicado com sucesso na rede social!', 'success');
      loadData();
    } catch (err: any) {
      showToast(err.message, 'error');
    } finally {
      setPublishing(false);
    }
  };

  const handleCreateAccount = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await api.createSocialAccount({
        entity_type: formData.entity_type,
        entity_id: formData.entity_id || communities[0]?.id,
        platform: formData.platform,
        account_name: formData.account_name,
        page_id_or_ig_id: formData.page_id_or_ig_id,
        access_token: formData.access_token || 'mock_token',
        status: 'active',
      });
      showToast('Conta de rede social vinculada com sucesso!', 'success');
      setModalOpen(false);
      loadData();
    } catch (err: any) {
      showToast('Erro ao vincular conta: ' + err.message, 'error');
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-slate-900 tracking-tight">
            Divulgação nas Redes Sociais (Meta API)
          </h1>
          <p className="text-xs text-slate-500 mt-0.5">
            Publicação de eventos aprovados nas contas oficiais do Instagram e Facebook da Paróquia e Comunidades.
          </p>
        </div>

        <button
          onClick={() => setModalOpen(true)}
          className="inline-flex items-center gap-2 bg-slate-900 hover:bg-slate-800 text-white font-semibold px-4 py-2.5 rounded-2xl text-xs shadow-sm transition"
        >
          <PlusCircle className="w-4 h-4 text-gold-400" />
          Conectar Nova Conta
        </button>
      </div>

      {/* Publish Form Card */}
      <div className="bg-white rounded-3xl p-6 shadow-sm border border-slate-200 space-y-4">
        <h3 className="text-sm font-bold text-slate-900 flex items-center gap-2">
          <Send className="w-4 h-4 text-gold-600" />
          Publicar Evento Aprovado
        </h3>

        <form onSubmit={handlePublish} className="grid grid-cols-1 sm:grid-cols-2 gap-4 text-xs">
          <div>
            <label className="font-semibold text-slate-700 block mb-1">
              Selecione o Evento Aprovado *
            </label>
            <select
              value={selectedEventId}
              onChange={(e) => setSelectedEventId(e.target.value)}
              className="w-full p-2.5 rounded-xl border border-slate-200 bg-white"
            >
              {approvedEvents.length === 0 ? (
                <option value="">Nenhum evento aprovado disponível</option>
              ) : (
                approvedEvents.map((ev) => (
                  <option key={ev.id} value={ev.id}>
                    {ev.title} ({ev.community_name})
                  </option>
                ))
              )}
            </select>
          </div>

          <div>
            <label className="font-semibold text-slate-700 block mb-1">
              Conta de Destino (Instagram / Facebook) *
            </label>
            <select
              value={selectedAccountId}
              onChange={(e) => setSelectedAccountId(e.target.value)}
              className="w-full p-2.5 rounded-xl border border-slate-200 bg-white"
            >
              {accounts.length === 0 ? (
                <option value="">Nenhuma conta conectada</option>
              ) : (
                accounts.map((acc) => (
                  <option key={acc.id} value={acc.id}>
                    {acc.account_name} ({acc.platform.toUpperCase()})
                  </option>
                ))
              )}
            </select>
          </div>

          <div className="sm:col-span-2 flex justify-end">
            <button
              type="submit"
              disabled={publishing || approvedEvents.length === 0 || accounts.length === 0}
              className="inline-flex items-center gap-2 bg-slate-900 hover:bg-slate-800 text-white font-bold px-6 py-2.5 rounded-xl text-xs transition disabled:opacity-50 shadow-sm"
            >
              <Send className="w-4 h-4 text-gold-400" />
              {publishing ? 'Publicando na Meta API...' : 'Publicar Agora'}
            </button>
          </div>
        </form>
      </div>

      {/* Connected Accounts Showcase */}
      <div className="bg-white rounded-3xl p-6 shadow-sm border border-slate-200 space-y-4">
        <h3 className="text-sm font-bold text-slate-900">Contas Conectadas</h3>
        <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-4">
          {accounts.map((acc) => (
            <div key={acc.id} className="p-4 rounded-2xl bg-slate-50 border border-slate-200 flex items-center justify-between">
              <div className="flex items-center gap-3">
                {acc.platform === 'instagram' ? (
                  <div className="p-2.5 rounded-xl bg-pink-100 text-pink-600">
                    <Instagram className="w-5 h-5" />
                  </div>
                ) : (
                  <div className="p-2.5 rounded-xl bg-blue-100 text-blue-600">
                    <Facebook className="w-5 h-5" />
                  </div>
                )}
                <div>
                  <span className="font-bold text-slate-900 text-xs block">{acc.account_name}</span>
                  <span className="text-[10px] text-slate-400 font-medium uppercase tracking-wider block">
                    {acc.platform}
                  </span>
                </div>
              </div>
              <span className="w-2 h-2 rounded-full bg-emerald-500" title="Ativa"></span>
            </div>
          ))}
        </div>
      </div>

      {/* New Account Modal */}
      {modalOpen && (
        <div className="fixed inset-0 z-50 bg-slate-950/70 backdrop-blur-sm flex items-center justify-center p-4">
          <div className="bg-white rounded-3xl max-w-md w-full p-6 shadow-2xl border border-slate-200 space-y-4 text-xs">
            <div className="flex items-center justify-between pb-3 border-b border-slate-100">
              <h3 className="text-base font-bold text-slate-900">Vincular Conta Meta (Instagram/Facebook)</h3>
              <button onClick={() => setModalOpen(false)} className="text-slate-400 hover:text-slate-600">
                <X className="w-5 h-5" />
              </button>
            </div>

            <form onSubmit={handleCreateAccount} className="space-y-4">
              <div>
                <label className="font-semibold text-slate-700 block mb-1">Plataforma</label>
                <select
                  value={formData.platform}
                  onChange={(e) => setFormData({ ...formData, platform: e.target.value })}
                  className="w-full p-2.5 rounded-xl border border-slate-200 bg-white"
                >
                  <option value="instagram">Instagram Graph API</option>
                  <option value="facebook">Facebook Graph API</option>
                </select>
              </div>

              <div>
                <label className="font-semibold text-slate-700 block mb-1">Nome de Exibição da Conta</label>
                <input
                  type="text"
                  required
                  placeholder="Ex: @matriz.saojose"
                  value={formData.account_name}
                  onChange={(e) => setFormData({ ...formData, account_name: e.target.value })}
                  className="w-full p-2.5 rounded-xl border border-slate-200"
                />
              </div>

              <div>
                <label className="font-semibold text-slate-700 block mb-1">Page ID ou Instagram Account ID</label>
                <input
                  type="text"
                  required
                  placeholder="Ex: 104859203847291"
                  value={formData.page_id_or_ig_id}
                  onChange={(e) => setFormData({ ...formData, page_id_or_ig_id: e.target.value })}
                  className="w-full p-2.5 rounded-xl border border-slate-200"
                />
              </div>

              <div>
                <label className="font-semibold text-slate-700 block mb-1">Access Token da Meta (OAuth)</label>
                <input
                  type="password"
                  placeholder="EAABw..."
                  value={formData.access_token}
                  onChange={(e) => setFormData({ ...formData, access_token: e.target.value })}
                  className="w-full p-2.5 rounded-xl border border-slate-200"
                />
                <span className="text-[10px] text-slate-400 mt-1 block">
                  Em ambiente de testes, se deixado em branco será gerada simulação com URL canônica.
                </span>
              </div>

              <div className="flex justify-end gap-2 pt-2 border-t border-slate-100">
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
                  Vincular Conta
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
};

