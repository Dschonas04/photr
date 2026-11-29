import { useState } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import { auth } from '../api/client';


export default function Register() {
  const navigate = useNavigate();
  const [form, setForm] = useState({ username: '', email: '', password: '' });
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setLoading(true);
    setError('');
    try {
      const res = await auth.register(form);
      localStorage.setItem('token', res.token);
      navigate('/dashboard');
    } catch {
      setError('Registrierung fehlgeschlagen. Bitte versuche es erneut.');
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="mitte">
      <div className="karte anmeldekarte">
        <h1>Registrieren</h1>
        {error && <div className="fehler" role="alert">{error}</div>}
        <form onSubmit={handleSubmit}>
          <label>Benutzername</label>
          <input type="text" required minLength={3} value={form.username}
            onChange={(e) => setForm({ ...form, username: e.target.value })} />
          <label>E-Mail</label>
          <input type="email" required value={form.email}
            onChange={(e) => setForm({ ...form, email: e.target.value })} />
          <label>Passwort</label>
          <input type="password" required minLength={6} value={form.password}
            onChange={(e) => setForm({ ...form, password: e.target.value })} />
          <button className="primaer breit-knopf" disabled={loading}>
            {loading ? 'Lädt …' : 'Konto erstellen'}
          </button>
        </form>
        <p className="unten"><Link to="/login">Bereits registriert? Anmelden</Link></p>
      </div>
    </main>
  );
}
