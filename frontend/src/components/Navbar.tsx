import { NavLink, Link, Outlet, useLocation, useNavigate } from 'react-router-dom';

// Rahmen wie in Nexora: Seitenleiste links mit Konto unten, Inhalt rechts.
// Einklappen (Strg+\), Breite und Darstellung regelt /darstellung.js.
const klasse = ({ isActive }: { isActive: boolean }) => (isActive ? 'aktiv' : '');

export default function Navbar() {
  const navigate = useNavigate();
  useLocation();
  const token = localStorage.getItem('token');

  function logout() {
    localStorage.removeItem('token');
    navigate('/login');
  }

  const marke = (
    <Link className="marke" to="/"><img src="/favicon.svg" alt="" width={22} height={22} />Photr</Link>
  );

  return (
    <div className="app">
      <header className="kopfzeile">
        <button type="button" className="symbolknopf" id="menueknopf" aria-label="Menü">☰</button>
        {marke}
      </header>
      <aside className="seitenleiste" id="seitenleiste">
        <button type="button" className="symbolknopf aufklappen" data-leiste-umschalten="" title="Seitenleiste zeigen (Strg+\)" aria-label="Seitenleiste zeigen">»</button>
        <div className="leistenkopf">
          {marke}
          <button type="button" className="symbolknopf" id="leiste-zu" data-leiste-umschalten="" title="Seitenleiste einklappen (Strg+\)" aria-label="Seitenleiste einklappen">«</button>
        </div>
        <nav className="leistenmenue" aria-label="Hauptmenü">
          <NavLink to="/" end className={klasse}>Entdecken</NavLink>
          {token ? (
            <>
              <NavLink to="/dashboard" className={klasse}>Meine Sammlungen</NavLink>
              <NavLink to="/scrapbooks/new" className={klasse}>Neue Sammlung</NavLink>
            </>
          ) : (
            <>
              <NavLink to="/login" className={klasse}>Anmelden</NavLink>
              <NavLink to="/register" className={klasse}>Registrieren</NavLink>
            </>
          )}
        </nav>
        <div className="leistenfuss">
          <button type="button" className="konto-knopf" id="kontoknopf" aria-haspopup="true" aria-expanded="false">
            <span className="konto-name">{token ? 'Konto' : 'Darstellung'}</span><span className="konto-pfeil">▾</span>
          </button>
          <div className="konto-menue" id="kontomenue" hidden>
            <div className="konto-menue-titel">Grundton</div>
            <div className="wahl" data-toene="" />
            <div className="konto-menue-titel">Akzent</div>
            <div className="wahl" data-akzente="" />
            {token && <button type="button" className="konto-menue-zeile" onClick={logout}>Abmelden</button>}
          </div>
        </div>
        <div className="leiste-kante" title="Ziehen ändert die Breite, Doppelklick setzt sie zurück" />
      </aside>
      <div className="inhalt">
        <Outlet />
      </div>
    </div>
  );
}
