import React, { useState, useEffect } from 'react';
import { Church, MapPin, Phone, Mail, Instagram, Facebook, Navigation } from 'lucide-react';
import { api } from '../../services/api';
import { Community } from '../../types';

export const CommunitiesPage: React.FC = () => {
  const [communities, setCommunities] = useState<Community[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    async function loadComms() {
      try {
        const data = await api.getCommunities();
        setCommunities(data);
      } finally {
        setLoading(false);
      }
    }
    loadComms();
  }, []);

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-3xl font-extrabold text-slate-900 tracking-tight">
          Nossas Igrejas e Comunidades
        </h1>
        <p className="text-sm text-slate-600 mt-1 max-w-2xl">
          Conheça a Igreja Matriz e as comunidades que compõem a Paróquia São José Operário,
          seus padroeiros, endereços e meios de contato.
        </p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        {communities.map((c) => (
          <div
            key={c.id}
            className="bg-white rounded-3xl shadow-sm border border-slate-200 overflow-hidden flex flex-col hover:shadow-md transition"
          >
            {c.main_photo_url ? (
              <div className="h-48 w-full overflow-hidden relative">
                <img src={c.main_photo_url} alt={c.name} className="w-full h-full object-cover" />
                <div className="absolute top-3 right-3 bg-slate-900/80 backdrop-blur-md text-gold-400 text-[10px] font-bold px-2.5 py-1 rounded-full uppercase">
                  Padroeiro(a): {c.patron_saint}
                </div>
              </div>
            ) : (
              <div className="h-28 bg-gradient-to-r from-slate-900 to-slate-800 p-4 flex items-end">
                <span className="text-gold-400 text-xs font-semibold uppercase tracking-wider">
                  {c.patron_saint}
                </span>
              </div>
            )}

            <div className="p-6 flex-1 flex flex-col justify-between space-y-4">
              <div>
                <h3 className="text-xl font-bold text-slate-900 leading-tight mb-2">{c.name}</h3>
                <p className="text-xs text-slate-600 line-clamp-3 leading-relaxed">
                  {c.description || 'Comunidade ativa da nossa paróquia.'}
                </p>
              </div>

              <div className="space-y-2 text-xs text-slate-600 pt-3 border-t border-slate-100">
                <div className="flex items-start gap-2">
                  <MapPin className="w-4 h-4 text-gold-600 shrink-0 mt-0.5" />
                  <span>{c.address}</span>
                </div>
                {c.phone && (
                  <div className="flex items-center gap-2">
                    <Phone className="w-4 h-4 text-slate-400 shrink-0" />
                    <span>{c.phone}</span>
                  </div>
                )}
                {c.email && (
                  <div className="flex items-center gap-2">
                    <Mail className="w-4 h-4 text-slate-400 shrink-0" />
                    <span>{c.email}</span>
                  </div>
                )}
              </div>

              <div className="pt-2 flex items-center justify-between gap-2 border-t border-slate-100">
                <div className="flex items-center gap-2">
                  {c.instagram && (
                    <a
                      href={c.instagram}
                      target="_blank"
                      rel="noreferrer"
                      className="p-2 rounded-lg bg-pink-50 text-pink-600 hover:bg-pink-100 transition"
                      title="Instagram da comunidade"
                    >
                      <Instagram className="w-4 h-4" />
                    </a>
                  )}
                  {c.facebook && (
                    <a
                      href={c.facebook}
                      target="_blank"
                      rel="noreferrer"
                      className="p-2 rounded-lg bg-blue-50 text-blue-600 hover:bg-blue-100 transition"
                      title="Facebook da comunidade"
                    >
                      <Facebook className="w-4 h-4" />
                    </a>
                  )}
                </div>

                <a
                  href={c.google_maps_url || `https://maps.google.com/?q=${encodeURIComponent(c.address)}`}
                  target="_blank"
                  rel="noreferrer"
                  className="inline-flex items-center gap-1.5 bg-slate-900 hover:bg-slate-800 text-white px-3.5 py-2 rounded-xl text-xs font-semibold shadow-sm transition"
                >
                  <Navigation className="w-3.5 h-3.5 text-gold-400" />
                  Como Chegar
                </a>
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

