import React, { useState } from 'react';
import { Link, useLocation } from 'react-router-dom';
import { Calendar, Church, Users, MapPin, Shield, LogOut, ChevronDown, UserCheck } from 'lucide-react';
import { useAuth } from '../../contexts/AuthContext';

export const Navbar: React.FC = () => {
  const { user, loginPassword, logout, canManageEvents, loading } = useAuth();
  const [roleMenuOpen, setRoleMenuOpen] = useState(false);
  const location = useLocation();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const submit = async (e: React.FormEvent) => {
    e.preventDefault(); setError('');
    try { await loginPassword(email, password); setPassword(''); setRoleMenuOpen(false); }
    catch { setError('Não foi possível entrar. Verifique suas credenciais ou contate a secretaria.'); }
  };

  const isActive = (path: string) => location.pathname === path;

  return (
    <header className="bg-slate-900 text-white sticky top-0 z-40 shadow-md border-b border-slate-800">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex items-center justify-between h-16">
          {/* Logo & Parish Name */}
          <Link to="/" className="flex items-center gap-3 group">
            <div className="w-10 h-10 rounded-xl bg-gold-600 flex items-center justify-center text-slate-950 font-bold shadow-md group-hover:bg-gold-500 transition">
              <Church className="w-6 h-6 text-slate-900" />
            </div>
            <div>
              <span className="font-bold text-lg text-white tracking-tight block leading-tight">
                São José Operário
              </span>
              <span className="text-xs text-gold-400 font-medium block">
                Agenda & Gestão Paroquial
              </span>
            </div>
          </Link>

          {/* Navigation Links */}
          <nav className="hidden md:flex items-center gap-1">
            <Link
              to="/"
              className={`px-3 py-2 rounded-lg text-sm font-medium transition ${
                isActive('/') ? 'bg-slate-800 text-gold-400' : 'text-slate-300 hover:text-white hover:bg-slate-800/60'
              }`}
            >
              <span className="flex items-center gap-1.5">
                <Calendar className="w-4 h-4" />
                Agenda Pública
              </span>
            </Link>
            <Link
              to="/comunidades"
              className={`px-3 py-2 rounded-lg text-sm font-medium transition ${
                isActive('/comunidades') ? 'bg-slate-800 text-gold-400' : 'text-slate-300 hover:text-white hover:bg-slate-800/60'
              }`}
            >
              <span className="flex items-center gap-1.5">
                <Church className="w-4 h-4" />
                Comunidades
              </span>
            </Link>
            <Link
              to="/pastorais"
              className={`px-3 py-2 rounded-lg text-sm font-medium transition ${
                isActive('/pastorais') ? 'bg-slate-800 text-gold-400' : 'text-slate-300 hover:text-white hover:bg-slate-800/60'
              }`}
            >
              <span className="flex items-center gap-1.5">
                <Users className="w-4 h-4" />
                Pastorais
              </span>
            </Link>
          </nav>

          {/* Right Action: Admin Area & Quick Role Switcher */}
          <div className="flex items-center gap-3">
            {canManageEvents && (
              <Link
                to="/admin"
                className="hidden sm:inline-flex items-center gap-2 bg-slate-800 hover:bg-slate-700 text-gold-400 border border-gold-500/30 px-3.5 py-1.5 rounded-lg text-xs font-semibold tracking-wide transition shadow-sm"
              >
                <Shield className="w-3.5 h-3.5" />
                Painel Administrativo
              </Link>
            )}

            {/* Quick Test Role Switcher / User Profile */}
            <div className="relative">
              <button
                onClick={() => setRoleMenuOpen(!roleMenuOpen)}
                className="flex items-center gap-2 bg-slate-800 hover:bg-slate-700/80 text-slate-200 px-3 py-1.5 rounded-lg text-xs font-medium border border-slate-700 transition"
                title="Acessar conta"
              >
                {user ? (
                  <>
                    <span className="w-2 h-2 rounded-full bg-emerald-400 animate-pulse"></span>
                    <span className="max-w-[130px] truncate">{user.name}</span>
                    <span className="text-[10px] uppercase font-bold px-1.5 py-0.5 rounded bg-slate-700 text-gold-400 border border-slate-600">
                      {user.role}
                    </span>
                  </>
                ) : (
                  <>
                    <UserCheck className="w-3.5 h-3.5 text-gold-400" />
                    <span>Entrar</span>
                  </>
                )}
                <ChevronDown className="w-3 h-3 text-slate-400" />
              </button>

              {roleMenuOpen && (
                <div
                  className="absolute right-0 mt-2 w-64 bg-slate-800 rounded-xl shadow-2xl border border-slate-700 py-2 z-50 text-xs"
                >
                  {!user ? (
                    <form className="p-3 space-y-2" onSubmit={submit}>
                      <label className="block text-slate-200" htmlFor="login-email">E-mail</label>
                      <input id="login-email" type="email" autoComplete="username" required value={email} onChange={e=>setEmail(e.target.value)} className="w-full rounded p-2 text-slate-900" />
                      <label className="block text-slate-200" htmlFor="login-password">Senha</label>
                      <input id="login-password" type="password" autoComplete="current-password" required value={password} onChange={e=>setPassword(e.target.value)} className="w-full rounded p-2 text-slate-900" />
                      <Link className="text-sm underline" to="/recuperar-senha" onClick={() => setRoleMenuOpen(false)}>Esqueci minha senha</Link>
                      {error && <p role="alert" className="text-rose-300">{error}</p>}
                      <button disabled={loading} type="submit" className="w-full rounded bg-gold-600 text-slate-900 p-2 font-bold">{loading?'Entrando…':'Entrar'}</button>
                    </form>
                  ) : (
                    <button onClick={async()=>{try { await logout(); } catch {setError('Sessão encerrada neste navegador; revogação remota não confirmada.');} setRoleMenuOpen(false);}} className="w-full text-left px-3 py-2 text-rose-400 flex gap-2"><LogOut className="w-3.5 h-3.5"/> Desconectar</button>
                  )}
                </div>
              )}
            </div>
          </div>
        </div>
      </div>
    </header>
  );
};

