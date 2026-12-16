import React from 'react';
import { Link } from 'react-router-dom';
import { Church, CalendarDays, Users, ArrowUpRight } from 'lucide-react';

export const Footer: React.FC = () => (
  <footer className="mt-20 border-t border-slate-800 bg-slate-950 text-slate-400">
    <div className="mx-auto max-w-7xl px-4 py-12 sm:px-6 lg:px-8">
      <div className="grid gap-10 sm:grid-cols-2 lg:grid-cols-[1.5fr_1fr_1fr]">
        <div>
          <div className="mb-4 flex items-center gap-3 text-white">
            <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-amber-400 text-slate-950"><Church className="h-5 w-5" /></span>
            <span className="text-lg font-extrabold tracking-tight">Agenda Paroquial</span>
          </div>
          <p className="max-w-sm text-sm leading-7 text-slate-400">
            Um espaço digital para acompanhar a programação, conhecer as comunidades e fortalecer a participação na vida paroquial.
          </p>
        </div>
        <div>
          <h2 className="mb-4 text-xs font-extrabold uppercase tracking-[0.16em] text-amber-300">Navegue</h2>
          <ul className="space-y-3 text-sm">
            <li><Link className="inline-flex items-center gap-2 transition hover:text-white" to="/"><CalendarDays className="h-4 w-4" />Agenda de eventos</Link></li>
            <li><Link className="inline-flex items-center gap-2 transition hover:text-white" to="/comunidades"><Church className="h-4 w-4" />Comunidades</Link></li>
            <li><Link className="inline-flex items-center gap-2 transition hover:text-white" to="/pastorais"><Users className="h-4 w-4" />Pastorais e movimentos</Link></li>
          </ul>
        </div>
        <div>
          <h2 className="mb-4 text-xs font-extrabold uppercase tracking-[0.16em] text-amber-300">Informações</h2>
          <p className="text-sm leading-7 text-slate-400">Os horários, endereços e canais oficiais serão apresentados conforme os dados cadastrados pela administração paroquial.</p>
          <Link to="/" className="mt-4 inline-flex items-center gap-1 text-sm font-bold text-white transition hover:text-amber-300">Voltar ao início <ArrowUpRight className="h-4 w-4" /></Link>
        </div>
      </div>
      <div className="mt-10 flex flex-col gap-2 border-t border-slate-800 pt-6 text-xs text-slate-500 sm:flex-row sm:items-center sm:justify-between">
        <span>© {new Date().getFullYear()} Agenda Paroquial. Todos os direitos reservados.</span>
        <span>Informação clara. Comunidade presente.</span>
      </div>
    </div>
  </footer>
);
