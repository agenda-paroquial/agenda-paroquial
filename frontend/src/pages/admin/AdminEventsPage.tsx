import React, { useState, useEffect } from 'react';
import {
  Calendar,
  PlusCircle,
  Copy,
  Edit3,
  CheckCircle2,
  AlertCircle,
  Clock,
  Eye,
  EyeOff,
  Sparkles,
  X,
  Share2,
} from 'lucide-react';
import { format, parseISO } from 'date-fns';
import { ptBR } from 'date-fns/locale';
import { api } from '../../services/api';
import { Event, Community, Pastoral, EventType } from '../../types';
import { useToast } from '../../contexts/ToastContext';

export const AdminEventsPage: React.FC = () => {
  const { showToast } = useToast();
  const [events, setEvents] = useState<Event[]>([]);
  const [communities, setCommunities] = useState<Community[]>([]);
  const [pastorals, setPastorals] = useState<Pastoral[]>([]);
  const [eventTypes, setEventTypes] = useState<EventType[]>([]);

  const [statusFilter, setStatusFilter] = useState<string>('');
  const [modalOpen, setModalOpen] = useState(false);
  const [editingEvent, setEditingEvent] = useState<Partial<Event> | null>(null);

  // Form fields
  const [formData, setFormData] = useState({
    title: '',
    description: '',
    event_type_id: '',
    community_id: '',
    organizing_pastoral_id: '',
    start_date: '',
    end_date: '',
    address: '',
    location_details: '',
    main_poster_url: '',
    instagram_url: '',
    facebook_url: '',
    is_public: true,
  });

  const loadData = async () => {
    try {
      const [evs, comms, pasts, types] = await Promise.all([
        api.getAdminEvents(statusFilter || undefined),
        api.getCommunities(),
        api.getPastorals(),
        api.getEventTypes(),
      ]);
      setEvents(evs);
      setCommunities(comms);
      setPastorals(pasts);
      setEventTypes(types);
    } catch (err: any) {
      showToast('Erro ao carregar dados: ' + err.message, 'error');
    }
  };

  useEffect(() => {
    loadData();
  }, [statusFilter]);

  const handleOpenNew = () => {
    setEditingEvent(null);
    setFormData({
      title: '',
      description: '',
      event_type_id: eventTypes[0]?.id || '',
      community_id: communities[0]?.id || '',
      organizing_pastoral_id: '',
      start_date: new Date(Date.now() + 86400000).toISOString().slice(0, 16),
      end_date: new Date(Date.now() + 86400000 + 7200000).toISOString().slice(0, 16),
      address: 'Praça da Matriz, 100 - Centro',
      location_details: 'Salão Paroquial',
      main_poster_url: '',
      instagram_url: '',
      facebook_url: '',
      is_public: true,
    });
    setModalOpen(true);
  };

  const handleEdit = (ev: Event) => {
    setEditingEvent(ev);
    setFormData({
      title: ev.title,
      description: ev.description || '',
      event_type_id: ev.event_type_id,
      community_id: ev.community_id,
      organizing_pastoral_id: ev.organizing_pastoral_id || '',
      start_date: ev.start_date.slice(0, 16),
      end_date: ev.end_date.slice(0, 16),
      address: ev.address || '',
      location_details: ev.location_details || '',
      main_poster_url: ev.main_poster_url || '',
      instagram_url: ev.instagram_url || '',
      facebook_url: ev.facebook_url || '',
      is_public: ev.is_public,
    });
    setModalOpen(true);
  };

  const handleDuplicate = async (id: string) => {
    try {
      await api.duplicateEvent(id);
      showToast('Evento duplicado para o próximo ano com sucesso!', 'success');
      loadData();
    } catch (err: any) {
      showToast('Erro ao duplicar evento: ' + err.message, 'error');
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      const payload: Partial<Event> = {
        title: formData.title,
        description: formData.description,
        event_type_id: formData.event_type_id,
        community_id: formData.community_id,
        organizing_pastoral_id: formData.organizing_pastoral_id || undefined,
        start_date: new Date(formData.start_date).toISOString(),
        end_date: new Date(formData.end_date).toISOString(),
        address: formData.address,
        location_details: formData.location_details,
        main_poster_url: formData.main_poster_url,
        instagram_url: formData.instagram_url,
        facebook_url: formData.facebook_url,
        is_public: formData.is_public,
      };

      if (editingEvent && editingEvent.id) {
        await api.updateEvent(editingEvent.id, payload);
        showToast('Evento atualizado! Se já aprovado e campos críticos mudaram, reavaliação foi acionada.', 'success');
      } else {
        await api.createEvent(payload);
        showToast('Evento cadastrado com sucesso!', 'success');
      }

      setModalOpen(false);
      loadData();
    } catch (err: any) {
      showToast('Erro ao salvar evento: ' + err.message, 'error');
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-slate-900 tracking-tight">Gestão de Eventos</h1>
          <p className="text-xs text-slate-500 mt-0.5">
            Cadastre eventos, reuniões e celebrações. A visibilidade pública é independente da aprovação.
          </p>
        </div>

        <button
          onClick={handleOpenNew}
          className="inline-flex items-center gap-2 bg-slate-900 hover:bg-slate-800 text-white font-semibold px-4 py-2.5 rounded-2xl text-xs shadow-sm transition"
        >
          <PlusCircle className="w-4 h-4 text-gold-400" />
          Cadastrar Novo Evento
        </button>
      </div>

      {/* Filter Tabs */}
      <div className="flex items-center gap-2 bg-white p-2 rounded-2xl border border-slate-200 overflow-x-auto text-xs">
        {['', 'approved', 'pending_approval', 'draft', 'rejected', 'correction_requested'].map((st) => (
          <button
            key={st}
            onClick={() => setStatusFilter(st)}
            className={`px-3 py-1.5 rounded-xl font-semibold capitalize whitespace-nowrap transition ${
              statusFilter === st ? 'bg-slate-900 text-white' : 'text-slate-600 hover:bg-slate-100'
            }`}
          >
            {st === '' ? 'Todos' : st.replace('_', ' ')}
          </button>
        ))}
      </div>

      {/* Events Table / Card List */}
      <div className="bg-white rounded-3xl shadow-sm border border-slate-200 overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead className="bg-slate-50 border-b border-slate-200 text-slate-500 font-bold uppercase tracking-wider">
              <tr>
                <th className="py-3.5 px-4">Evento</th>
                <th className="py-3.5 px-4">Tipo & Comunidade</th>
                <th className="py-3.5 px-4">Data e Hora</th>
                <th className="py-3.5 px-4">Visibilidade</th>
                <th className="py-3.5 px-4">Situação</th>
                <th className="py-3.5 px-4 text-right">Ações</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100 text-slate-700">
              {events.map((ev) => (
                <tr key={ev.id} className="hover:bg-slate-50/80 transition">
                  <td className="py-3.5 px-4 font-semibold text-slate-900">
                    <span className="block">{ev.title}</span>
                    {ev.organizing_pastoral_name && (
                      <span className="text-[10px] text-slate-400 font-normal">
                        Pastoral: {ev.organizing_pastoral_name}
                      </span>
                    )}
                  </td>
                  <td className="py-3.5 px-4">
                    <span className="font-medium text-slate-800 block">{ev.event_type_name}</span>
                    <span className="text-[10px] text-slate-500 block">{ev.community_name}</span>
                  </td>
                  <td className="py-3.5 px-4">
                    <span className="block font-medium">
                      {format(parseISO(ev.start_date), "dd/MM/yyyy 'às' HH:mm", { locale: ptBR })}
                    </span>
                  </td>
                  <td className="py-3.5 px-4">
                    {ev.is_public ? (
                      <span className="inline-flex items-center gap-1 text-emerald-700 bg-emerald-50 px-2.5 py-0.5 rounded-full font-semibold text-[10px]">
                        <Eye className="w-3 h-3" /> Pública
                      </span>
                    ) : (
                      <span className="inline-flex items-center gap-1 text-slate-600 bg-slate-100 px-2.5 py-0.5 rounded-full font-semibold text-[10px]">
                        <EyeOff className="w-3 h-3" /> Interna
                      </span>
                    )}
                  </td>
                  <td className="py-3.5 px-4">
                    <span
                      className={`inline-block px-2.5 py-0.5 rounded-full font-bold uppercase text-[10px] ${
                        ev.status === 'approved'
                          ? 'bg-emerald-100 text-emerald-800'
                          : ev.status === 'pending_approval'
                          ? 'bg-amber-100 text-amber-800'
                          : ev.status === 'rejected'
                          ? 'bg-rose-100 text-rose-800'
                          : 'bg-slate-200 text-slate-700'
                      }`}
                    >
                      {ev.status}
                    </span>
                    {ev.previous_version_data && (
                      <span className="block text-[9px] text-amber-600 font-medium mt-0.5">
                        Versão anterior preservada
                      </span>
                    )}
                  </td>
                  <td className="py-3.5 px-4 text-right space-x-1 whitespace-nowrap">
                    <button
                      onClick={() => handleEdit(ev)}
                      className="p-1.5 rounded-lg text-slate-600 hover:text-slate-900 hover:bg-slate-200 transition"
                      title="Editar evento"
                    >
                      <Edit3 className="w-4 h-4" />
                    </button>
                    <button
                      onClick={() => handleDuplicate(ev.id)}
                      className="p-1.5 rounded-lg text-slate-600 hover:text-slate-900 hover:bg-slate-200 transition"
                      title="Duplicar evento para o próximo ano"
                    >
                      <Copy className="w-4 h-4" />
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      {/* Create / Edit Modal */}
      {modalOpen && (
        <div className="fixed inset-0 z-50 bg-slate-950/70 backdrop-blur-sm flex items-center justify-center p-4 overflow-y-auto">
          <div className="bg-white rounded-3xl max-w-2xl w-full p-6 sm:p-8 shadow-2xl border border-slate-200 my-8">
            <div className="flex items-center justify-between pb-4 border-b border-slate-100 mb-6">
              <h3 className="text-lg font-bold text-slate-900">
                {editingEvent ? 'Editar Evento' : 'Cadastrar Novo Evento'}
              </h3>
              <button
                onClick={() => setModalOpen(false)}
                className="text-slate-400 hover:text-slate-600 p-1 rounded-lg"
              >
                <X className="w-5 h-5" />
              </button>
            </div>

            <form onSubmit={handleSubmit} className="space-y-4 text-xs">
              <div>
                <label className="font-semibold text-slate-700 block mb-1">Título do Evento *</label>
                <input
                  type="text"
                  required
                  value={formData.title}
                  onChange={(e) => setFormData({ ...formData, title: e.target.value })}
                  className="w-full p-2.5 rounded-xl border border-slate-200 focus:ring-2 focus:ring-gold-500 outline-none text-xs"
                  placeholder="Ex: Reunião Mensal, Quermesse de São José, Noite da Pizza..."
                />
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div>
                  <label className="font-semibold text-slate-700 block mb-1">Tipo de Evento *</label>
                  <select
                    value={formData.event_type_id}
                    onChange={(e) => setFormData({ ...formData, event_type_id: e.target.value })}
                    className="w-full p-2.5 rounded-xl border border-slate-200 focus:ring-2 focus:ring-gold-500 outline-none bg-white text-xs"
                  >
                    {eventTypes.map((t) => (
                      <option key={t.id} value={t.id}>
                        {t.name} {t.requires_approval ? '(Exige Aprovação)' : '(Aprovação Imediata)'}
                      </option>
                    ))}
                  </select>
                </div>

                <div>
                  <label className="font-semibold text-slate-700 block mb-1">Comunidade Responsável *</label>
                  <select
                    value={formData.community_id}
                    onChange={(e) => setFormData({ ...formData, community_id: e.target.value })}
                    className="w-full p-2.5 rounded-xl border border-slate-200 focus:ring-2 focus:ring-gold-500 outline-none bg-white text-xs"
                  >
                    {communities.map((c) => (
                      <option key={c.id} value={c.id}>
                        {c.name}
                      </option>
                    ))}
                  </select>
                </div>
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div>
                  <label className="font-semibold text-slate-700 block mb-1">Data e Hora de Início *</label>
                  <input
                    type="datetime-local"
                    required
                    value={formData.start_date}
                    onChange={(e) => setFormData({ ...formData, start_date: e.target.value })}
                    className="w-full p-2.5 rounded-xl border border-slate-200 focus:ring-2 focus:ring-gold-500 outline-none text-xs"
                  />
                </div>

                <div>
                  <label className="font-semibold text-slate-700 block mb-1">Data e Hora de Término *</label>
                  <input
                    type="datetime-local"
                    required
                    value={formData.end_date}
                    onChange={(e) => setFormData({ ...formData, end_date: e.target.value })}
                    className="w-full p-2.5 rounded-xl border border-slate-200 focus:ring-2 focus:ring-gold-500 outline-none text-xs"
                  />
                </div>
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div>
                  <label className="font-semibold text-slate-700 block mb-1">Pastoral Organizadora</label>
                  <select
                    value={formData.organizing_pastoral_id}
                    onChange={(e) => setFormData({ ...formData, organizing_pastoral_id: e.target.value })}
                    className="w-full p-2.5 rounded-xl border border-slate-200 focus:ring-2 focus:ring-gold-500 outline-none bg-white text-xs"
                  >
                    <option value="">Nenhuma (Evento Paroquial Geral)</option>
                    {pastorals.map((p) => (
                      <option key={p.id} value={p.id}>
                        {p.name}
                      </option>
                    ))}
                  </select>
                </div>

                <div>
                  <label className="font-semibold text-slate-700 block mb-1">Espaço / Sala</label>
                  <input
                    type="text"
                    value={formData.location_details}
                    onChange={(e) => setFormData({ ...formData, location_details: e.target.value })}
                    className="w-full p-2.5 rounded-xl border border-slate-200 focus:ring-2 focus:ring-gold-500 outline-none text-xs"
                    placeholder="Ex: Salão Paroquial, Sala 01..."
                  />
                </div>
              </div>

              <div>
                <label className="font-semibold text-slate-700 block mb-1">URL do Cartaz Principal</label>
                <input
                  type="url"
                  value={formData.main_poster_url}
                  onChange={(e) => setFormData({ ...formData, main_poster_url: e.target.value })}
                  className="w-full p-2.5 rounded-xl border border-slate-200 focus:ring-2 focus:ring-gold-500 outline-none text-xs"
                  placeholder="https://..."
                />
              </div>

              <div>
                <label className="font-semibold text-slate-700 block mb-1">Descrição do Evento</label>
                <textarea
                  rows={3}
                  value={formData.description}
                  onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                  className="w-full p-2.5 rounded-xl border border-slate-200 focus:ring-2 focus:ring-gold-500 outline-none text-xs"
                  placeholder="Detalhes, programação, recomendações para os fiéis..."
                ></textarea>
              </div>

              {/* Public Visibility Toggle */}
              <div className="p-4 bg-slate-50 rounded-2xl border border-slate-200 flex items-center justify-between">
                <div>
                  <span className="font-bold text-slate-800 block">Exibir na Agenda Pública?</span>
                  <span className="text-[11px] text-slate-500 block">
                    Se marcado como público, aparecerá para os fiéis (sujeito à aprovação se o tipo exigir).
                  </span>
                </div>
                <input
                  type="checkbox"
                  checked={formData.is_public}
                  onChange={(e) => setFormData({ ...formData, is_public: e.target.checked })}
                  className="w-5 h-5 text-gold-600 rounded focus:ring-gold-500"
                />
              </div>

              <div className="pt-4 border-t border-slate-100 flex justify-end gap-3">
                <button
                  type="button"
                  onClick={() => setModalOpen(false)}
                  className="px-4 py-2 rounded-xl text-slate-600 hover:bg-slate-100 font-semibold transition"
                >
                  Cancelar
                </button>
                <button
                  type="submit"
                  className="px-5 py-2 rounded-xl bg-slate-900 hover:bg-slate-800 text-white font-bold transition shadow-sm"
                >
                  {editingEvent ? 'Salvar Alterações' : 'Cadastrar Evento'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
};

