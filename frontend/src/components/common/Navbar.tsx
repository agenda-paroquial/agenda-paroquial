import React, { useState } from 'react';
import { Link, useLocation } from 'react-router-dom';
import { Calendar, Church, Users, Shield, LogOut, ChevronDown, UserCheck, Menu, X } from 'lucide-react';
import { useAuth } from '../../contexts/AuthContext';

const links = [
  { to: '/', label: 'Agenda', icon: Calendar },
  { to: '/comunidades', label: 'Comunidades', icon: Church },
  { to: '/pastorais', label: 'Pastorais', icon: Users },
];

export const Navbar: React.FC = () => {
  const { user, loginPassword, logout, isAdmin, loading } = useAuth();
  const [accountOpen, setAccountOpen] = useState(false);
  const [mobileOpen, setMobileOpen] = useState(false);
  const location = useLocation();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');

  const submit = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setError('');
    try {
      await loginPassword(email.trim(), password);
      setPassword('');
      setAccountOpen(false);
    } catch {
      setError('Não foi possível entrar. Confira os dados ou procure a secretaria.');
    }
  };

  const isActive = (path: string) => location.pathname === path;

  return (
    <header className="sticky top-0 z-40 border-b border-slate-800 bg-slate-950 text-white shadow-lg shadow-slate-950/10">
      <div className="mx-auto flex h-[72px] max-w-7xl items-center justify-between gap-4 px-4 sm:px-6 lg:px-8">
        <Link to="/" className="flex min-w-0 items-center gap-3" onClick={() => setMobileOpen(false)}>
          <span className="flex h-11 w-11 shrink-0 items-center justify-center rounded-2xl bg-amber-400 text-slate-950 shadow-sm">
            <Church className="h-6 w-6" />
          </span>
          <span className="min-w-0">
            <span className="block truncate text-base font-extrabold tracking-tight sm:text-lg">Agenda Paroquial</span>
            <span className="block text-[11px] font-medium tracking-wide text-amber-300">Comunidade, fé e serviço</span>
          </span>
        </Link>

        <nav aria-label="Navegação principal" className="hidden items-center gap-1 md:flex">
          {links.map(({ to, label, icon: Icon }) => (
            <Link key={to} to={to} aria-current={isActive(to) ? 'page' : undefined}
              className={`inline-flex items-center gap-2 rounded-xl px-4 py-2.5 text-sm font-semibold transition ${isActive(to) ? 'bg-white/10 text-amber-300' : 'text-slate-300 hover:bg-white/5 hover:text-white'}`}>
              <Icon className="h-4 w-4" />{label}
            </Link>
          ))}
        </nav>

        <div className="flex shrink-0 items-center gap-2">
          {isAdmin && (
            <Link to="/admin/visao-geral" className="hidden items-center gap-2 rounded-xl border border-amber-400/30 bg-amber-400/10 px-3 py-2 text-xs font-bold text-amber-200 transition hover:bg-amber-400/20 sm:inline-flex">
              <Shield className="h-4 w-4" />Painel
            </Link>
          )}
          <div className="relative">
            <button type="button" onClick={() => setAccountOpen(!accountOpen)} aria-expanded={accountOpen}
              className="inline-flex items-center gap-2 rounded-xl border border-white/10 bg-white/5 px-3 py-2.5 text-xs font-bold text-slate-100 transition hover:bg-white/10">
              <UserCheck className="h-4 w-4 text-amber-300" />
              <span className="hidden sm:inline">{user ? user.name : 'Entrar'}</span>
              <ChevronDown className="h-3.5 w-3.5 text-slate-400" />
            </button>
            {accountOpen && (
              <div className="absolute right-0 mt-3 w-[min(19rem,calc(100vw-2rem))] rounded-2xl border border-slate-700 bg-slate-900 p-1 shadow-2xl">
                {user ? (
                  <div className="space-y-2 p-3">
                    <div className="border-b border-slate-700 pb-3">
                      <p className="font-bold text-white">{user.name}</p>
                      <p className="mt-1 text-xs text-slate-400">{user.email}</p>
                      <p className="mt-2 inline-flex rounded-full bg-amber-400/10 px-2 py-1 text-[10px] font-bold uppercase text-amber-300">{user.role}</p>
                    </div>
                    {isAdmin && <Link to="/admin/visao-geral" onClick={() => setAccountOpen(false)} className="block rounded-lg px-3 py-2 text-sm text-slate-200 hover:bg-white/5">Abrir painel administrativo</Link>}
                    <button type="button" onClick={async () => { try { await logout(); } catch { setError('A sessão foi encerrada localmente, mas o servidor não confirmou a revogação.'); } setAccountOpen(false); }}
                      className="flex w-full items-center gap-2 rounded-lg px-3 py-2 text-left text-sm font-semibold text-rose-300 hover:bg-rose-400/10">
                      <LogOut className="h-4 w-4" />Sair
                    </button>
                  </div>
                ) : (
                  <form className="space-y-3 p-4" onSubmit={submit}>
                    <div><label className="mb-1 block text-xs font-semibold text-slate-300" htmlFor="login-email">E-mail</label><input id="login-email" type="email" autoComplete="username" required value={email} onChange={e => setEmail(e.target.value)} className="w-full rounded-lg border border-slate-600 bg-slate-800 px-3 py-2.5 text-sm text-white outline-none focus:border-amber-400" /></div>
                    <div><label className="mb-1 block text-xs font-semibold text-slate-300" htmlFor="login-password">Senha</label><input id="login-password" type="password" autoComplete="current-password" required value={password} onChange={e => setPassword(e.target.value)} className="w-full rounded-lg border border-slate-600 bg-slate-800 px-3 py-2.5 text-sm text-white outline-none focus:border-amber-400" /></div>
                    <Link className="inline-block text-xs font-medium text-amber-300 underline-offset-4 hover:underline" to="/recuperar-senha" onClick={() => setAccountOpen(false)}>Esqueci minha senha</Link>
                    {error && <p role="alert" className="text-xs text-rose-300">{error}</p>}
                    <button disabled={loading} type="submit" className="w-full rounded-lg bg-amber-400 px-3 py-2.5 text-sm font-extrabold text-slate-950 transition hover:bg-amber-300 disabled:opacity-50">{loading ? 'Entrando…' : 'Entrar'}</button>
                  </form>
                )}
              </div>
            )}
          </div>
          <button type="button" aria-label={mobileOpen ? 'Fechar menu' : 'Abrir menu'} aria-expanded={mobileOpen}
            onClick={() => setMobileOpen(!mobileOpen)} className="inline-flex h-10 w-10 items-center justify-center rounded-xl border border-white/10 text-slate-200 hover:bg-white/10 md:hidden">
            {mobileOpen ? <X className="h-5 w-5" /> : <Menu className="h-5 w-5" />}
          </button>
        </div>
      </div>

      {mobileOpen && (
        <nav aria-label="Navegação móvel" className="border-t border-white/10 bg-slate-900 px-4 py-3 md:hidden">
          <div className="mx-auto grid max-w-7xl gap-1">
            {links.map(({ to, label, icon: Icon }) => (
              <Link key={to} to={to} onClick={() => setMobileOpen(false)} aria-current={isActive(to) ? 'page' : undefined}
                className={`flex items-center gap-3 rounded-xl px-3 py-3 text-sm font-semibold ${isActive(to) ? 'bg-white/10 text-amber-300' : 'text-slate-200 hover:bg-white/5'}`}>
                <Icon className="h-4 w-4" />{label}
              </Link>
            ))}
            {isAdmin && <Link to="/admin/visao-geral" onClick={() => setMobileOpen(false)} className="flex items-center gap-3 rounded-xl px-3 py-3 text-sm font-semibold text-amber-200 hover:bg-white/5"><Shield className="h-4 w-4" />Painel administrativo</Link>}
          </div>
        </nav>
      )}
    </header>
  );
};
