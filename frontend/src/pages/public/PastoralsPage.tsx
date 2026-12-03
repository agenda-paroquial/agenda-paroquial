import React, { useState, useEffect } from 'react';
import { Users, User, HeartHandshake, Church } from 'lucide-react';
import { api } from '../../services/api';
import { Pastoral } from '../../types';

export const PastoralsPage: React.FC = () => {
  const [pastorals, setPastorals] = useState<Pastoral[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    async function loadPastorals() {
      try {
        const data = await api.getPastorals();
        setPastorals(data);
      } finally {
        setLoading(false);
      }
    }
    loadPastorals();
  }, []);

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-3xl font-extrabold text-slate-900 tracking-tight">
          Pastorais e Movimentos
        </h1>
        <p className="text-sm text-slate-600 mt-1 max-w-2xl">
          Conheça as pastorais atuantes na Paróquia São José Operário, seus coordenadores,
          suplentes e frentes de evangelização e serviço comunitário.
        </p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        {pastorals.map((p) => (
          <div
            key={p.id}
            className="bg-white rounded-3xl shadow-sm border border-slate-200 overflow-hidden flex flex-col hover:shadow-md transition"
          >
            {p.main_photo_url && (
              <div className="h-44 w-full overflow-hidden">
                <img src={p.main_photo_url} alt={p.name} className="w-full h-full object-cover" />
              </div>
            )}
            <div className="p-6 flex-1 flex flex-col justify-between space-y-4">
              <div>
                <h3 className="text-xl font-bold text-slate-900 leading-tight mb-2">{p.name}</h3>
                <p className="text-xs text-slate-600 leading-relaxed line-clamp-3">
                  {p.description || 'Pastoral a serviço da Igreja e da comunidade.'}
                </p>
              </div>

              <div className="space-y-2 pt-3 border-t border-slate-100 text-xs">
                {p.coordinator_name && (
                  <div className="flex items-center gap-2 text-slate-700">
                    <User className="w-4 h-4 text-gold-600 shrink-0" />
                    <span>
                      Coordenador(a): <strong>{p.coordinator_name}</strong>
                    </span>
                  </div>
                )}
                {p.substitute_name && (
                  <div className="flex items-center gap-2 text-slate-600">
                    <HeartHandshake className="w-4 h-4 text-purple-600 shrink-0" />
                    <span>
                      Suplente: <strong>{p.substitute_name}</strong>
                    </span>
                  </div>
                )}
                <div className="flex items-center gap-2 text-slate-500 pt-1">
                  <Users className="w-4 h-4 text-slate-400 shrink-0" />
                  <span>
                    {p.member_count || 0} {p.member_count === 1 ? 'membro ativo' : 'membros ativos'}
                  </span>
                </div>
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

