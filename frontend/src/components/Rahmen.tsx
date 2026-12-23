import { useEffect } from 'react';
import { Link, NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom';
import { useKonto } from '../konto';
import { ABGEMELDET } from '../api/client';
import { Symbol } from './Symbol';

// Rahmen wie in Nexora: Seitenleiste links mit Konto unten, Inhalt rechts.
// Einklappen (Strg+\), Breite und Darstellung regelt /darstellung.js.
const klasse = ({ isActive }: { isActive: boolean }) => (isActive ? 'aktiv' : '');
const kuerzel = (n: string) => n.split(/[\s._-]+/).filter(Boolean).map((w) => w[0]).join('').slice(0, 2).toUpperCase();

export default function Rahmen() {
  const { nutzer, abmelden } = useKonto();
  const navigate = useNavigate();
  const ort = useLocation();

  useEffect(() => {
    const weg = () => navigate('/anmelden', { state: { zurueck: ort.pathname } });
    window.addEventListener(ABGEMELDET, weg);
    return () => window.removeEventListener(ABGEMELDET, weg);
  }, [navigate, ort.pathname]);

  useEffect(() => { document.getElementById('hauptinhalt')?.scrollTo(0, 0); }, [ort.pathname]);

  const marke = <Link className="marke" to="/"><img src="/favicon.svg" alt="" width={22} height={22} />Photr</Link>;

  return (
    <div className="app">
      <a className="sprung" href="#hauptinhalt">Zum Inhalt</a>
      <header className="kopfzeile">
        <button type="button" className="symbolknopf" id="menueknopf" aria-label="Menü"><Symbol name="menu" /></button>
        {marke}
      </header>
      <aside className="seitenleiste" id="seitenleiste">
        <button type="button" className="symbolknopf aufklappen" data-leiste-umschalten="" title="Seitenleiste zeigen (Strg+\)" aria-label="Seitenleiste zeigen"><Symbol name="panel-left-open" /></button>
        <div className="leistenkopf">
          {marke}
          <button type="button" className="symbolknopf" id="leiste-zu" data-leiste-umschalten="" title="Seitenleiste einklappen (Strg+\)" aria-label="Seitenleiste einklappen"><Symbol name="panel-left-close" /></button>
        </div>
        <nav className="leistenmenue" aria-label="Hauptmenü">
          <NavLink to="/" end className={klasse}><Symbol name="compass" />Entdecken</NavLink>
          {nutzer ? (
            <>
              <NavLink to="/meine" className={klasse}><Symbol name="images" />Meine Sammlungen</NavLink>
              <NavLink to="/neu" className={klasse}><Symbol name="plus" />Neue Sammlung</NavLink>
            </>
          ) : (
            <NavLink to="/anmelden" className={klasse}><Symbol name="log-in" />Anmelden</NavLink>
          )}
        </nav>
        <div className="leistenfuss">
          <button type="button" className="konto-knopf" id="kontoknopf" aria-haspopup="true" aria-expanded="false">
            {nutzer && <span className="kuerzel" aria-hidden="true">{kuerzel(nutzer.username)}</span>}
            <span className="konto-name">{nutzer ? nutzer.username : 'Darstellung'}</span>
            <span className="konto-pfeil"><Symbol name="chevron-down" /></span>
          </button>
          <div className="konto-menue" id="kontomenue" hidden>
            {nutzer && <div className="konto-menue-kopf"><strong>{nutzer.username}</strong><span className="muted">{nutzer.email}</span></div>}
            <div className="konto-menue-titel">Darstellung</div>
            <div className="wahl" data-toene="" />
            <div className="konto-menue-titel">Akzent</div>
            <div className="wahl" data-akzente="" />
            {nutzer && <button type="button" className="konto-menue-zeile" onClick={() => { abmelden(); navigate('/'); }}>Abmelden</button>}
          </div>
        </div>
        <div className="leiste-kante" title="Ziehen ändert die Breite, Doppelklick setzt sie zurück" />
      </aside>
      <div className="inhalt" id="hauptinhalt" tabIndex={-1}>
        <Outlet />
      </div>
    </div>
  );
}
