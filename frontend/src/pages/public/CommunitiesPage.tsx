import React, { useEffect, useState } from 'react';
import { Church, MapPin, Phone, Mail, Instagram, Facebook, Navigation, RefreshCw } from 'lucide-react';
import { api } from '../../services/api';
import { Community } from '../../types';

export const CommunitiesPage: React.FC = () => {
  const [communities, setCommunities] = useState<Community[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(false);
  const [retry, setRetry] = useState(0);

  useEffect(() => {
    let active = true;
    setLoading(true);
    setError(false);
    api.getCommunities()
      .then(data => { if (active) setCommunities(data); })
      .catch(() => { if (active) setError(true); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [retry]);

  return (
    <div className="space-y-8">
      <header className="max-w-3xl">
        <p className="mb-2 text-xs font-extrabold uppercase tracking-[0.18em] text-amber-700">Nossa comunidade</p>
        <h1 className="text-3xl font-extrabold tracking-tight text-slate-950 sm:text-4xl">Igrejas e comunidades</h1>
        <p className="mt-3 text-sm leading-7 text-slate-600 sm:text-base">Conheça os locais que fazem parte da vida paroquial, consulte os endereços e encontre os canais de contato cadastrados.</p>
      </header>

      {loading ? <div role="status" className="rounded-2xl border border-slate-200 bg-white p-10 text-center text-sm text-slate-500">Carregando comunidades…</div>
      : error ? <div role="alert" className="rounded-2xl border border-rose-200 bg-rose-50 p-8 text-center"><p className="font-bold text-rose-900">Não foi possível carregar as comunidades.</p><p className="mt-1 text-sm text-rose-800">Verifique a conexão com a API e tente novamente.</p><button onClick={() => setRetry(v => v + 1)} className="mt-4 inline-flex items-center gap-2 rounded-xl bg-slate-900 px-4 py-2 text-sm font-bold text-white"><RefreshCw className="h-4 w-4"/>Tentar novamente</button></div>
      : communities.length === 0 ? <div className="rounded-2xl border border-dashed border-slate-300 bg-white p-12 text-center"><Church className="mx-auto h-10 w-10 text-slate-300"/><p className="mt-3 font-bold text-slate-800">Nenhuma comunidade cadastrada</p><p className="mt-1 text-sm text-slate-500">As comunidades aparecerão aqui quando forem cadastradas pela administração.</p></div>
      : <div className="grid grid-cols-1 gap-6 md:grid-cols-2 xl:grid-cols-3">
        {communities.map(c => (
          <article key={c.id} className="flex flex-col overflow-hidden rounded-3xl border border-slate-200 bg-white shadow-sm transition hover:-translate-y-0.5 hover:shadow-lg">
            {c.main_photo_url ? <img src={c.main_photo_url} alt={c.name} className="h-48 w-full object-cover" loading="lazy"/> : <div className="flex h-36 items-center justify-center bg-gradient-to-br from-slate-900 to-slate-700 text-amber-300"><Church className="h-12 w-12"/></div>}
            <div className="flex flex-1 flex-col gap-5 p-6">
              <div><p className="text-[10px] font-extrabold uppercase tracking-[0.16em] text-amber-700">{c.patron_saint || 'Comunidade paroquial'}</p><h2 className="mt-2 text-xl font-extrabold text-slate-950">{c.name}</h2><p className="mt-2 text-sm leading-6 text-slate-600">{c.description || 'Informações desta comunidade.'}</p></div>
              <div className="space-y-2 border-t border-slate-100 pt-4 text-sm text-slate-600">
                {c.address && <p className="flex items-start gap-2"><MapPin className="mt-0.5 h-4 w-4 shrink-0 text-amber-600"/><span>{c.address}</span></p>}
                {c.phone && <p className="flex items-center gap-2"><Phone className="h-4 w-4 shrink-0 text-slate-400"/>{c.phone}</p>}
                {c.email && <p className="flex items-center gap-2 break-all"><Mail className="h-4 w-4 shrink-0 text-slate-400"/>{c.email}</p>}
              </div>
              <div className="mt-auto flex items-center justify-between border-t border-slate-100 pt-4">
                <div className="flex gap-2">
                  {c.instagram && <a aria-label={`Instagram de ${c.name}`} href={c.instagram} target="_blank" rel="noreferrer" className="rounded-lg bg-slate-100 p-2 text-slate-600 hover:bg-amber-100 hover:text-amber-800"><Instagram className="h-4 w-4"/></a>}
                  {c.facebook && <a aria-label={`Facebook de ${c.name}`} href={c.facebook} target="_blank" rel="noreferrer" className="rounded-lg bg-slate-100 p-2 text-slate-600 hover:bg-amber-100 hover:text-amber-800"><Facebook className="h-4 w-4"/></a>}
                </div>
                {c.address && <a href={c.google_maps_url || `https://maps.google.com/?q=${encodeURIComponent(c.address)}`} target="_blank" rel="noreferrer" className="inline-flex items-center gap-2 rounded-xl bg-slate-950 px-3.5 py-2.5 text-xs font-bold text-white transition hover:bg-slate-800"><Navigation className="h-3.5 w-3.5 text-amber-300"/>Como chegar</a>}
              </div>
            </div>
          </article>
        ))}
      </div>}
    </div>
  );
};
