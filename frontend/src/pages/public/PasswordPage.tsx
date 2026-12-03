import { FormEvent, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { api } from '../../services/api';

export function PasswordPage({ reset = false }: { reset?: boolean }) {
  const [link] = useState(() => new URLSearchParams(window.location.hash.slice(1)));
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [confirmation, setConfirmation] = useState('');
  const [busy, setBusy] = useState(false);
  const [done, setDone] = useState(false);
  const [error, setError] = useState('');
  const hash = link.get('token_hash');
  const type = link.get('type');
  const valid = !reset || Boolean(hash && (type === 'recovery' || type === 'invite'));

  useEffect(() => {
    if (reset && window.location.hash) {
      window.history.replaceState(window.history.state, '', window.location.pathname);
    }
  }, [reset]);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError('');
    if (reset && password !== confirmation) {
      setError('As senhas precisam ser iguais.');
      return;
    }
    setBusy(true);
    try {
      if (reset && type && hash) {
        await api.setPassword(type, hash, password);
        setPassword('');
        setConfirmation('');
      } else {
        await api.recoverPassword(email.trim());
      }
      setDone(true);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : 'Não foi possível concluir. Tente novamente.');
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="mx-auto max-w-md space-y-5 rounded-2xl bg-white p-6 shadow-sm sm:p-8">
      <h1 className="text-2xl font-bold">{reset ? 'Definir senha' : 'Recuperar senha'}</h1>
      {done ? (
        <p role="status">{reset ? 'Senha definida. Volte à agenda para entrar.' : 'Se o endereço estiver cadastrado, você receberá um e-mail com as instruções.'}</p>
      ) : !valid ? (
        <p role="alert">O link está incompleto. <Link className="underline" to="/recuperar-senha">Solicitar um novo link</Link></p>
      ) : (
        <form onSubmit={submit} className="space-y-4">
          {reset ? (
            <>
              <label className="block">Nova senha
                <input className="mt-1 w-full rounded-lg border p-2" type="password" autoComplete="new-password" required minLength={12} maxLength={72} value={password} onChange={event => setPassword(event.target.value)} />
              </label>
              <label className="block">Confirmar nova senha
                <input className="mt-1 w-full rounded-lg border p-2" type="password" autoComplete="new-password" required minLength={12} maxLength={72} value={confirmation} onChange={event => setConfirmation(event.target.value)} />
              </label>
            </>
          ) : (
            <label className="block">E-mail
              <input className="mt-1 w-full rounded-lg border p-2" type="email" autoComplete="email" required maxLength={150} value={email} onChange={event => setEmail(event.target.value)} />
            </label>
          )}
          {error && <p role="alert" className="text-red-700">{error}</p>}
          <button disabled={busy} className="rounded-lg bg-slate-900 px-4 py-2 text-white disabled:opacity-50">
            {busy ? 'Aguarde…' : reset ? 'Salvar senha' : 'Enviar instruções'}
          </button>
        </form>
      )}
      <Link className="inline-block underline" to="/">Voltar à agenda</Link>
    </section>
  );
}
