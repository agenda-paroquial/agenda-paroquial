import React, { useState, useEffect } from 'react';
import { UserCheck, Search, PlusCircle, History, Shield, AlertCircle, X } from 'lucide-react';
import { api } from '../../services/api';
import { Person, PastoralMember } from '../../types';
import { useToast } from '../../contexts/ToastContext';

export const PeoplePage: React.FC = () => {
  const { showToast } = useToast();
  const [people, setPeople] = useState<Person[]>([]);
  const [searchQuery, setSearchQuery] = useState('');
  const [modalOpen, setModalOpen] = useState(false);
  const [historyModalOpen, setHistoryModalOpen] = useState(false);
  const [selectedPerson, setSelectedPerson] = useState<Person | null>(null);
  const [history, setHistory] = useState<PastoralMember[]>([]);

  // Form state
  const [formData, setFormData] = useState({
    full_name: '',
    birth_date: '',
    gender: 'Não informado',
    profile_photo_url: '',
  });

  const loadPeople = async () => {
    try {
      const data = await api.searchPeople(searchQuery);
      setPeople(data);
    } catch (err: any) {
      showToast('Erro ao buscar pessoas: ' + err.message, 'error');
    }
  };

  useEffect(() => {
    loadPeople();
  }, [searchQuery]);

  const handleOpenNew = () => {
    setFormData({
      full_name: '',
      birth_date: '',
      gender: 'Não informado',
      profile_photo_url: '',
    });
    setModalOpen(true);
  };

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      // Prior check for duplicate names
      const existing = await api.searchPeople(formData.full_name);
      if (existing.length > 0) {
        const exact = existing.find((p) => p.full_name.toLowerCase() === formData.full_name.toLowerCase());
        if (exact) {
          if (!confirm(`Atenção: Já existe um cadastro para "${exact.full_name}". Deseja criar outro registro separado?`)) {
            return;
          }
        }
      }

      await api.createPerson({
        full_name: formData.full_name,
        birth_date: formData.birth_date || undefined,
        gender: formData.gender,
        profile_photo_url: formData.profile_photo_url || undefined,
        status: 'active',
      });

      showToast('Pessoa cadastrada com sucesso no Cadastro Único!', 'success');
      setModalOpen(false);
      loadPeople();
    } catch (err: any) {
      showToast('Erro ao cadastrar pessoa: ' + err.message, 'error');
    }
  };

  const handleViewHistory = async (person: Person) => {
    setSelectedPerson(person);
    try {
      const hist = await api.getPersonHistory(person.id);
      setHistory(hist);
      setHistoryModalOpen(true);
    } catch (err: any) {
      showToast('Erro ao buscar histórico: ' + err.message, 'error');
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-slate-900 tracking-tight">Cadastro Único de Pessoas</h1>
          <p className="text-xs text-slate-500 mt-0.5">
            Registro centralizado e protegido (LGPD). Evita cadastros duplicados entre pastorais.
          </p>
        </div>

        <button
          onClick={handleOpenNew}
          className="inline-flex items-center gap-2 bg-slate-900 hover:bg-slate-800 text-white font-semibold px-4 py-2.5 rounded-2xl text-xs shadow-sm transition"
        >
          <PlusCircle className="w-4 h-4 text-gold-400" />
          Cadastrar Nova Pessoa
        </button>
      </div>

      {/* Search Input */}
      <div className="bg-white p-3 rounded-2xl border border-slate-200 flex items-center gap-2">
        <Search className="w-4 h-4 text-slate-400 ml-2" />
        <input
          type="text"
          placeholder="Pesquisar por nome para verificar existência prévia..."
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          className="w-full text-xs outline-none bg-transparent"
        />
      </div>

      {/* People Table */}
      <div className="bg-white rounded-3xl shadow-sm border border-slate-200 overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead className="bg-slate-50 border-b border-slate-200 text-slate-500 font-bold uppercase tracking-wider">
              <tr>
                <th className="py-3.5 px-4">Nome Completo</th>
                <th className="py-3.5 px-4">Data Nasc.</th>
                <th className="py-3.5 px-4">Sexo</th>
                <th className="py-3.5 px-4">Situação</th>
                <th className="py-3.5 px-4 text-right">Histórico Pastoral</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100 text-slate-700">
              {people.map((p) => (
                <tr key={p.id} className="hover:bg-slate-50/80 transition">
                  <td className="py-3.5 px-4 font-semibold text-slate-900 flex items-center gap-3">
                    {p.profile_photo_url ? (
                      <img src={p.profile_photo_url} alt={p.full_name} className="w-7 h-7 rounded-full object-cover" />
                    ) : (
                      <div className="w-7 h-7 rounded-full bg-slate-200 text-slate-700 flex items-center justify-center font-bold text-[10px]">
                        {p.full_name.charAt(0)}
                      </div>
                    )}
                    <span>{p.full_name}</span>
                  </td>
                  <td className="py-3.5 px-4 text-slate-600">{p.birth_date || '—'}</td>
                  <td className="py-3.5 px-4 text-slate-600">{p.gender || '—'}</td>
                  <td className="py-3.5 px-4">
                    <span className="inline-block px-2 py-0.5 rounded-full text-[10px] font-bold uppercase bg-emerald-100 text-emerald-800">
                      {p.status}
                    </span>
                  </td>
                  <td className="py-3.5 px-4 text-right">
                    <button
                      onClick={() => handleViewHistory(p)}
                      className="inline-flex items-center gap-1.5 text-gold-700 hover:text-gold-900 font-semibold text-xs"
                    >
                      <History className="w-3.5 h-3.5" />
                      Histórico
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      {/* New Person Modal */}
      {modalOpen && (
        <div className="fixed inset-0 z-50 bg-slate-950/70 backdrop-blur-sm flex items-center justify-center p-4">
          <div className="bg-white rounded-3xl max-w-md w-full p-6 shadow-2xl border border-slate-200 space-y-4">
            <div className="flex items-center justify-between pb-3 border-b border-slate-100">
              <h3 className="text-base font-bold text-slate-900">Novo Cadastro Único (LGPD)</h3>
              <button onClick={() => setModalOpen(false)} className="text-slate-400 hover:text-slate-600">
                <X className="w-5 h-5" />
              </button>
            </div>

            <form onSubmit={handleCreate} className="space-y-4 text-xs">
              <div>
                <label className="font-semibold text-slate-700 block mb-1">Nome Completo *</label>
                <input
                  type="text"
                  required
                  placeholder="Ex: João Pereira da Silva"
                  value={formData.full_name}
                  onChange={(e) => setFormData({ ...formData, full_name: e.target.value })}
                  className="w-full p-2.5 rounded-xl border border-slate-200"
                />
              </div>

              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="font-semibold text-slate-700 block mb-1">Data de Nascimento</label>
                  <input
                    type="date"
                    value={formData.birth_date}
                    onChange={(e) => setFormData({ ...formData, birth_date: e.target.value })}
                    className="w-full p-2.5 rounded-xl border border-slate-200"
                  />
                </div>
                <div>
                  <label className="font-semibold text-slate-700 block mb-1">Sexo</label>
                  <select
                    value={formData.gender}
                    onChange={(e) => setFormData({ ...formData, gender: e.target.value })}
                    className="w-full p-2.5 rounded-xl border border-slate-200 bg-white"
                  >
                    <option value="Não informado">Não informado</option>
                    <option value="Masculino">Masculino</option>
                    <option value="Feminino">Feminino</option>
                  </select>
                </div>
              </div>

              <div>
                <label className="font-semibold text-slate-700 block mb-1">Foto de Perfil (Opcional, máx 1)</label>
                <input
                  type="url"
                  placeholder="https://..."
                  value={formData.profile_photo_url}
                  onChange={(e) => setFormData({ ...formData, profile_photo_url: e.target.value })}
                  className="w-full p-2.5 rounded-xl border border-slate-200"
                />
              </div>

              <div className="p-3 bg-slate-50 rounded-2xl border border-slate-200 text-[11px] text-slate-500 flex items-start gap-2">
                <Shield className="w-4 h-4 text-slate-400 shrink-0 mt-0.5" />
                <span>
                  Os dados pessoais são protegidos conforme a LGPD e visíveis apenas a coordenadores e administradores autorizados.
                </span>
              </div>

              <div className="flex justify-end gap-2 pt-2">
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
                  Salvar Cadastro
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Pastoral History Modal */}
      {historyModalOpen && selectedPerson && (
        <div className="fixed inset-0 z-50 bg-slate-950/70 backdrop-blur-sm flex items-center justify-center p-4">
          <div className="bg-white rounded-3xl max-w-lg w-full p-6 shadow-2xl border border-slate-200 space-y-4">
            <div className="flex items-center justify-between pb-3 border-b border-slate-100">
              <h3 className="text-base font-bold text-slate-900">
                Histórico Pastoral: {selectedPerson.full_name}
              </h3>
              <button onClick={() => setHistoryModalOpen(false)} className="text-slate-400 hover:text-slate-600">
                <X className="w-5 h-5" />
              </button>
            </div>

            <div className="space-y-3 max-h-80 overflow-y-auto text-xs">
              {history.length === 0 ? (
                <p className="py-6 text-center text-slate-400">Nenhuma participação registrada até o momento.</p>
              ) : (
                history.map((h) => (
                  <div key={h.id} className="p-3.5 bg-slate-50 rounded-2xl border border-slate-200">
                    <div className="flex items-center justify-between font-semibold text-slate-900">
                      <span>{h.person_name}</span>
                      <span className="text-[10px] uppercase font-bold text-gold-700 bg-gold-100 px-2 py-0.5 rounded-full">
                        {h.role}
                      </span>
                    </div>
                    <div className="text-[11px] text-slate-500 mt-1">
                      Entrada: {h.joined_at?.slice(0, 10)} {h.left_at ? `• Saída: ${h.left_at.slice(0, 10)}` : '• Ativo'}
                    </div>
                    {h.notes && <p className="text-[11px] text-slate-600 mt-1 italic">Obs: {h.notes}</p>}
                  </div>
                ))
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

