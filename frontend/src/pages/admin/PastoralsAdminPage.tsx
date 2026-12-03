import React, { useState, useEffect } from 'react';
import { Users, User, PieChart, BarChart2, PlusCircle, Trash2 } from 'lucide-react';
import { api } from '../../services/api';
import { Pastoral, PastoralMember, Person } from '../../types';
import { useToast } from '../../contexts/ToastContext';

export const PastoralsAdminPage: React.FC = () => {
  const { showToast } = useToast();
  const [pastorals, setPastorals] = useState<Pastoral[]>([]);
  const [selectedPastoral, setSelectedPastoral] = useState<Pastoral | null>(null);
  const [members, setMembers] = useState<PastoralMember[]>([]);
  const [reports, setReports] = useState<any>(null);

  // Add member modal
  const [modalOpen, setModalOpen] = useState(false);
  const [searchPersonQuery, setSearchPersonQuery] = useState('');
  const [searchedPeople, setSearchedPeople] = useState<Person[]>([]);
  const [selectedPersonId, setSelectedPersonId] = useState('');
  const [memberRole, setMemberRole] = useState('member');

  const loadData = async () => {
    try {
      const [pasts, reps] = await Promise.all([
        api.getPastorals(),
        api.getPastoralReports(),
      ]);
      setPastorals(pasts);
      setReports(reps);
      if (pasts.length > 0 && !selectedPastoral) {
        setSelectedPastoral(pasts[0]);
      }
    } catch (err: any) {
      showToast('Erro ao carregar dados: ' + err.message, 'error');
    }
  };

  useEffect(() => {
    loadData();
  }, []);

  useEffect(() => {
    if (selectedPastoral) {
      api.getPastoralMembers(selectedPastoral.id)
        .then(setMembers)
        .catch(() => {});
    }
  }, [selectedPastoral]);

  const handleSearchPerson = async (query: string) => {
    setSearchPersonQuery(query);
    if (query.length >= 2) {
      const res = await api.searchPeople(query);
      setSearchedPeople(res);
    } else {
      setSearchedPeople([]);
    }
  };

  const handleAddMember = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedPastoral || !selectedPersonId) return;

    try {
      await api.addPastoralMember(selectedPastoral.id, {
        person_id: selectedPersonId,
        role: memberRole,
      });
      showToast('Participante vinculado com sucesso à pastoral!', 'success');
      setModalOpen(false);
      // reload members
      const updated = await api.getPastoralMembers(selectedPastoral.id);
      setMembers(updated);
      loadData();
    } catch (err: any) {
      showToast('Erro ao vincular membro: ' + err.message, 'error');
    }
  };

  const handleRemoveMember = async (personId: string) => {
    if (!selectedPastoral) return;
    if (!confirm('Deseja registrar o encerramento da participação desta pessoa nesta pastoral?')) return;

    try {
      await api.removePastoralMember(selectedPastoral.id, personId);
      showToast('Participação encerrada com histórico preservado!', 'success');
      const updated = await api.getPastoralMembers(selectedPastoral.id);
      setMembers(updated);
      loadData();
    } catch (err: any) {
      showToast('Erro ao remover: ' + err.message, 'error');
    }
  };

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-2xl font-bold text-slate-900 tracking-tight">
          Gestão de Pastorais e Relatórios
        </h1>
        <p className="text-xs text-slate-500 mt-0.5">
          Acompanhamento de participantes ativos, histórico de participação e estatísticas demográficas.
        </p>
      </div>

      {/* Demographics / Reports Summary */}
      {reports && (
        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          <div className="bg-white p-5 rounded-3xl border border-slate-200 shadow-sm space-y-3">
            <div className="flex items-center justify-between">
              <span className="text-xs font-semibold text-slate-500 uppercase tracking-wider">
                Total de Pessoas Envolvidas
              </span>
              <Users className="w-5 h-5 text-indigo-500" />
            </div>
            <div className="text-3xl font-extrabold text-slate-900">
              {reports.total_participants}
            </div>
            <span className="text-[11px] text-slate-400 block">
              {reports.active_participants} com participação ativa atualmente
            </span>
          </div>

          <div className="bg-white p-5 rounded-3xl border border-slate-200 shadow-sm space-y-3">
            <span className="text-xs font-semibold text-slate-500 uppercase tracking-wider block">
              Distribuição por Faixa Etária
            </span>
            <div className="space-y-1.5 text-xs">
              {reports.age_demographics &&
                Object.entries(reports.age_demographics).map(([group, count]: any) => (
                  <div key={group} className="flex items-center justify-between text-slate-700">
                    <span>{group}</span>
                    <span className="font-bold text-slate-900 bg-slate-100 px-2 py-0.5 rounded-lg">
                      {count}
                    </span>
                  </div>
                ))}
            </div>
          </div>

          <div className="bg-white p-5 rounded-3xl border border-slate-200 shadow-sm space-y-3">
            <span className="text-xs font-semibold text-slate-500 uppercase tracking-wider block">
              Membros Ativos por Pastoral
            </span>
            <div className="space-y-1.5 text-xs max-h-36 overflow-y-auto">
              {reports.members_by_pastoral &&
                Object.entries(reports.members_by_pastoral).map(([name, count]: any) => (
                  <div key={name} className="flex items-center justify-between text-slate-700">
                    <span className="truncate max-w-[160px]">{name}</span>
                    <span className="font-bold text-slate-900 bg-gold-100 text-gold-900 px-2 py-0.5 rounded-lg">
                      {count}
                    </span>
                  </div>
                ))}
            </div>
          </div>
        </div>
      )}

      {/* Pastoral Selection & Members Management */}
      <div className="bg-white rounded-3xl p-6 border border-slate-200 shadow-sm space-y-6">
        <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
          <div className="flex items-center gap-3">
            <select
              value={selectedPastoral?.id || ''}
              onChange={(e) => {
                const found = pastorals.find((p) => p.id === e.target.value);
                if (found) setSelectedPastoral(found);
              }}
              className="text-base font-bold text-slate-900 p-2 rounded-xl border border-slate-200 bg-white"
            >
              {pastorals.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name}
                </option>
              ))}
            </select>
          </div>

          <button
            onClick={() => setModalOpen(true)}
            className="inline-flex items-center gap-2 bg-slate-900 hover:bg-slate-800 text-white font-semibold px-4 py-2 rounded-2xl text-xs transition"
          >
            <PlusCircle className="w-4 h-4 text-gold-400" />
            Vincular Participante
          </button>
        </div>

        {/* Members Table */}
        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead className="bg-slate-50 border-b border-slate-200 text-slate-500 font-bold uppercase tracking-wider">
              <tr>
                <th className="py-3 px-4">Participante</th>
                <th className="py-3 px-4">Função</th>
                <th className="py-3 px-4">Data de Entrada</th>
                <th className="py-3 px-4">Situação</th>
                <th className="py-3 px-4 text-right">Ação</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100 text-slate-700">
              {members.map((m) => (
                <tr key={m.id} className="hover:bg-slate-50 transition">
                  <td className="py-3 px-4 font-semibold text-slate-900">{m.person_name}</td>
                  <td className="py-3 px-4">
                    <span className="font-medium capitalize">{m.role}</span>
                  </td>
                  <td className="py-3 px-4 text-slate-500">{m.joined_at?.slice(0, 10)}</td>
                  <td className="py-3 px-4">
                    <span
                      className={`inline-block px-2 py-0.5 rounded-full text-[10px] font-bold uppercase ${
                        m.status === 'active'
                          ? 'bg-emerald-100 text-emerald-800'
                          : 'bg-slate-200 text-slate-600'
                      }`}
                    >
                      {m.status}
                    </span>
                  </td>
                  <td className="py-3 px-4 text-right">
                    {m.status === 'active' && (
                      <button
                        onClick={() => handleRemoveMember(m.person_id)}
                        className="text-rose-600 hover:text-rose-800 font-semibold"
                        title="Registrar encerramento de participação"
                      >
                        Encerrar Participação
                      </button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      {/* Modal to Link Member */}
      {modalOpen && (
        <div className="fixed inset-0 z-50 bg-slate-950/70 backdrop-blur-sm flex items-center justify-center p-4">
          <div className="bg-white rounded-3xl max-w-md w-full p-6 shadow-2xl border border-slate-200 space-y-4 text-xs">
            <h3 className="text-base font-bold text-slate-900">
              Vincular à {selectedPastoral?.name}
            </h3>

            <div>
              <label className="font-semibold text-slate-700 block mb-1">
                Pesquisar Pessoa no Cadastro Único *
              </label>
              <input
                type="text"
                placeholder="Digite pelo menos 2 letras do nome..."
                value={searchPersonQuery}
                onChange={(e) => handleSearchPerson(e.target.value)}
                className="w-full p-2.5 rounded-xl border border-slate-200 outline-none"
              />
            </div>

            {searchedPeople.length > 0 && (
              <div className="max-h-36 overflow-y-auto space-y-1 p-2 bg-slate-50 rounded-xl border border-slate-200">
                {searchedPeople.map((p) => (
                  <button
                    key={p.id}
                    type="button"
                    onClick={() => {
                      setSelectedPersonId(p.id);
                      setSearchPersonQuery(p.full_name);
                      setSearchedPeople([]);
                    }}
                    className="w-full text-left p-2 rounded-lg hover:bg-gold-100/60 transition flex items-center justify-between"
                  >
                    <span className="font-semibold text-slate-800">{p.full_name}</span>
                    <span className="text-[10px] text-slate-400">{p.birth_date || ''}</span>
                  </button>
                ))}
              </div>
            )}

            <div>
              <label className="font-semibold text-slate-700 block mb-1">Função na Pastoral</label>
              <select
                value={memberRole}
                onChange={(e) => setMemberRole(e.target.value)}
                className="w-full p-2.5 rounded-xl border border-slate-200 bg-white"
              >
                <option value="member">Membro / Participante</option>
                <option value="coordinator">Coordenador(a)</option>
                <option value="substitute">Suplente</option>
              </select>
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
                type="button"
                onClick={handleAddMember}
                disabled={!selectedPersonId}
                className="px-5 py-2 rounded-xl font-bold bg-slate-900 hover:bg-slate-800 text-white shadow-sm disabled:opacity-50"
              >
                Confirmar Vínculo
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

