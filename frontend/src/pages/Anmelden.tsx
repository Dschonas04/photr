import { useState } from 'react';
import { Link, Navigate, useLocation, useNavigate } from 'react-router-dom';
import { auth, meldung } from '../api/client';
import { useKonto } from '../konto';
import { useTitel } from '../hooks/titel';

export function Anmelden() {
  useTitel('Anmelden');
  const { nutzer, angemeldet, registrierung } = useKonto();
  const navigate = useNavigate();
  const ort = useLocation();
  const zurueck = (ort.state as { zurueck?: string } | null)?.zurueck || '/meine';
  const [form, setForm] = useState({ email: '', password: '' });
  const [fehler, setFehler] = useState('');
  const [laeuft, setLaeuft] = useState(false);

  if (nutzer) return <Navigate to={zurueck} replace />;

  async function absenden(e: React.FormEvent) {
    e.preventDefault();
    setLaeuft(true); setFehler('');
    try {
      angemeldet(await auth.login(form));
      navigate(zurueck, { replace: true });
    } catch (err) {
      setFehler(meldung(err));
    } finally {
      setLaeuft(false);
    }
  }

  return (
    <main className="mitte">
      <div className="karte anmeldekarte">
        <div className="anmeldemarke"><img src="/favicon.svg" alt="" width={22} height={22} />Photr</div>
        <h1>Anmelden</h1>
        {fehler && <div className="fehler" role="alert">{fehler}</div>}
        <form onSubmit={absenden}>
          <label htmlFor="email">E-Mail-Adresse</label>
          <input id="email" type="email" autoComplete="email" required autoFocus value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} />
          <label htmlFor="passwort">Passwort</label>
          <input id="passwort" type="password" autoComplete="current-password" required value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} />
          <button className="primaer breit-knopf" disabled={laeuft}>{laeuft ? 'Wird angemeldet …' : 'Anmelden'}</button>
        </form>
        {registrierung && <p className="unten muted">Noch kein Konto? <Link to="/registrieren">Registrieren</Link></p>}
      </div>
    </main>
  );
}

export function Registrieren() {
  useTitel('Registrieren');
  const { nutzer, angemeldet, registrierung } = useKonto();
  const navigate = useNavigate();
  const [form, setForm] = useState({ username: '', email: '', password: '' });
  const [fehler, setFehler] = useState('');
  const [laeuft, setLaeuft] = useState(false);

  if (nutzer) return <Navigate to="/meine" replace />;

  async function absenden(e: React.FormEvent) {
    e.preventDefault();
    setLaeuft(true); setFehler('');
    try {
      angemeldet(await auth.register(form));
      navigate('/meine', { replace: true });
    } catch (err) {
      setFehler(meldung(err));
    } finally {
      setLaeuft(false);
    }
  }

  return (
    <main className="mitte">
      <div className="karte anmeldekarte">
        <div className="anmeldemarke"><img src="/favicon.svg" alt="" width={22} height={22} />Photr</div>
        <h1>Konto anlegen</h1>
        {!registrierung ? (
          <p className="muted">Neue Konten legt hier nur die Verwaltung an. <Link to="/anmelden">Zur Anmeldung</Link></p>
        ) : (
          <>
            {fehler && <div className="fehler" role="alert">{fehler}</div>}
            <form onSubmit={absenden}>
              <label htmlFor="name">Benutzername</label>
              <input id="name" type="text" autoComplete="username" required minLength={3} maxLength={50} autoFocus value={form.username} onChange={(e) => setForm({ ...form, username: e.target.value })} />
              <label htmlFor="email">E-Mail-Adresse</label>
              <input id="email" type="email" autoComplete="email" required value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} />
              <label htmlFor="passwort">Passwort</label>
              <input id="passwort" type="password" autoComplete="new-password" required minLength={10} value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} />
              <span className="klein muted">Mindestens 10 Zeichen.</span>
              <button className="primaer breit-knopf" disabled={laeuft}>{laeuft ? 'Wird angelegt …' : 'Konto anlegen'}</button>
            </form>
            <p className="unten muted">Schon registriert? <Link to="/anmelden">Anmelden</Link></p>
          </>
        )}
      </div>
    </main>
  );
}
