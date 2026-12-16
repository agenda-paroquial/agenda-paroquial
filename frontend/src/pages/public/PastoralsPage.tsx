import React, { useEffect, useState } from 'react';
import { Users, User, HeartHandshake, Church, RefreshCw } from 'lucide-react';
import { api } from '../../services/api';
import { Pastoral } from '../../types';

export const PastoralsPage: React.FC = () => {
  const [pastorals, setPastorals] = useState<Pastoral[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(false);
  const [retry, setRetry] = useState(0);

  useEffect(() => {
    let active = true;
    setLoading(true);
    setError(false);
    api.getPastorals().then(data => { if (active) setPastorals(data); })
      .catch(() => { if (active) setError(true); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [retry]);

  return (
    <div className="space-y-8">
      <header className="max-w-3xl">
        <p className="mb-2 text-xs font-extrabold uppercase tracking-[0.18em] text-amber-700">Serviço e missão</p>
        <h1 className="text-3xl font-extrabold tracking-tight text-slate-950 sm:text-4xl">Pastorais e movimentos</h1>
        <p className="mt-3 text-sm leading-7 text-slate-600 sm:text-base">Conheça os grupos e serviços pastorais, suas atividades e as informações de contato cadastradas pela administração.</p>
      </header>
      {loading ? <div role="status" className="rounded-2xl border border-slate-200 bg-white p-10 text-center text-sm text-slate-500">Carregando pastorais…</div>
      : error ? <div role="alert" className="rounded-2xl border border-rose-200 bg-rose-50 p-8 text-center"><p className="font-bold text-rose-900">Não foi possível carregar as pastorais.</p><p className="mt-1 text-sm text-rose-800">Verifique a conexão com a API e tente novamente.</p><button onClick={() => setRetry(v => v + 1)} className="mt-4 inline-flex items-center gap-2 rounded-xl bg-slate-900 px-4 py-2 text-sm font-bold text-white"><RefreshCw className="h-4 w-4"/>Tentar novamente</button></div>
      : pastorals.length === 0 ? <div className="rounded-2xl border border-dashed border-slate-300 bg-white p-12 text-center"><Church className="mx-auto h-10 w-10 text-slate-300"/><p className="mt-3 font-bold text-slate-800">Nenhuma pastoral cadastrada</p><p className="mt-1 text-sm text-slate-500">As pastorais aparecerão aqui quando forem cadastradas pela administração.</p></div>
      : <div className="grid grid-cols-1 gap-6 md:grid-cols-2 xl:grid-cols-3">
        {pastorals.map(p => <article key={p.id} className="flex flex-col overflow-hidden rounded-3xl border border-slate-200 bg-white shadow-sm transition hover:-translate-y-0.5 hover:shadow-lg">
          {p.main_photo_url ? <img src={p.main_photo_url} alt={p.name} className="h-44 w-full object-cover" loading="lazy"/> : <div className="flex h-32 items-center justify-center bg-gradient-to-br from-slate-900 to-slate-700 text-amber-300"><Users className="h-10 w-10"/></div>}
          <div className="flex flex-1 flex-col gap-5 p-6">
            <div><h2 className="text-xl font-extrabold text-slate-950">{p.name}</h2><p className="mt-2 text-sm leading-6 text-slate-600">{p.description || 'Informações desta pastoral.'}</p></div>
            {(p.coordinator_name || p.substitute_name || p.member_count !== undefined) && <div className="space-y-3 border-t border-slate-100 pt-4 text-sm">
              {p.coordinator_name && <p className="flex items-center gap-2 text-slate-700"><User className="h-4 w-4 text-amber-600"/><span>Coordenação: <strong>{p.coordinator_name}</strong></span></p>}
              {p.substitute_name && <p className="flex items-center gap-2 text-slate-600"><HeartHandshake className="h-4 w-4 text-slate-400"/><span>Suplência: <strong>{p.substitute_name}</strong></span></p>}
              {p.member_count !== undefined && <p className="flex items-center gap-2 text-slate-500"><Users className="h-4 w-4"/>{p.member_count} {p.member_count === 1 ? 'membro ativo' : 'membros ativos'}</p>}
            </div>}
          </div>
        </article>)}
      </div>}
    </div>
  );
};
