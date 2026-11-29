import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { meldung, scrapbooks } from '../api/client';
import type { Scrapbook } from '../types';
import SammlungKarte from '../components/SammlungKarte';
import { useKonto } from '../konto';
import { useTitel } from '../hooks/titel';

export default function Entdecken() {
  useTitel('Entdecken');
  const { nutzer } = useKonto();
  const [liste, setListe] = useState<Scrapbook[] | null>(null);
  const [fehler, setFehler] = useState('');
  const [suche, setSuche] = useState('');

  useEffect(() => {
    scrapbooks.listPublic().then(setListe).catch((e) => setFehler(meldung(e)));
  }, []);

  const s = suche.trim().toLowerCase();
  const sichtbar = (liste || []).filter((b) => !s || `${b.title} ${b.description} ${b.owner}`.toLowerCase().includes(s));

  return (
    <main>
      <div className="leiste">
        <h1>Entdecken</h1>
        {nutzer ? <Link to="/neu" className="knopf primaer">Neue Sammlung</Link> : <Link to="/anmelden" className="knopf">Anmelden</Link>}
      </div>
      <p className="muted unterzeile">Öffentliche Sammlungen: Bilder mit Text, angelegt und geteilt von allen hier.</p>
      {liste && liste.length > 0 && (
        <div className="filter"><input type="search" placeholder="Sammlungen durchsuchen" value={suche} onChange={(e) => setSuche(e.target.value)} aria-label="Suchen" /></div>
      )}
      {fehler ? (
        <div className="fehler" role="alert">{fehler}</div>
      ) : !liste ? (
        <div className="sammlungen">{[0, 1, 2].map((i) => <div key={i} className="sammlung platzhalter" />)}</div>
      ) : liste.length === 0 ? (
        <div className="leer"><strong>Noch nichts zu sehen</strong>Es gibt noch keine öffentlichen Sammlungen.</div>
      ) : sichtbar.length === 0 ? (
        <div className="leer"><strong>Keine Treffer</strong>Keine Sammlung passt zu „{suche}“.</div>
      ) : (
        <div className="sammlungen">{sichtbar.map((b) => <SammlungKarte key={b.id} s={b} besitzerZeigen />)}</div>
      )}
    </main>
  );
}
