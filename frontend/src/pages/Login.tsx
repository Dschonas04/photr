import { useState } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import { auth } from '../api/client';


export default function Login() {
  const navigate = useNavigate();
  const [form, setForm] = useState({ email: '', password: '' });
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setLoading(true);
    setError('');
    try {
      const res = await auth.login(form);
      localStorage.setItem('token', res.token);
      navigate('/dashboard');
    } catch {
      setError('Ungültige E-Mail oder Passwort');
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="mitte">
      <div className="karte anmeldekarte">
        <h1>Anmelden</h1>
        {error && <div className="fehler" role="alert">{error}</div>}
        <form onSubmit={handleSubmit}>
          <label>E-Mail</label>
          <input type="email" required value={form.email}
            onChange={(e) => setForm({ ...form, email: e.target.value })} />
          <label>Passwort</label>
          <input type="password" required value={form.password}
            onChange={(e) => setForm({ ...form, password: e.target.value })} />
          <button className="primaer breit-knopf" disabled={loading}>
            {loading ? 'Lädt …' : 'Anmelden'}
          </button>
        </form>
        <p className="unten"><Link to="/register">Noch kein Konto? Registrieren</Link></p>
      </div>
    </main>
  );
}
