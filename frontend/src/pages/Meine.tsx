import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { meldung, scrapbooks } from '../api/client';
import type { Scrapbook } from '../types';
import SammlungKarte from '../components/SammlungKarte';
import { useTitel } from '../hooks/titel';

export default function Meine() {
  useTitel('Meine Sammlungen');
  const [liste, setListe] = useState<Scrapbook[] | null>(null);
  const [fehler, setFehler] = useState('');

  useEffect(() => {
    scrapbooks.list().then(setListe).catch((e) => setFehler(meldung(e)));
  }, []);

  return (
    <main>
      <div className="leiste">
        <h1>Meine Sammlungen</h1>
        <Link to="/neu" className="knopf primaer">Neue Sammlung</Link>
      </div>
      {fehler ? (
        <div className="fehler" role="alert">{fehler}</div>
      ) : !liste ? (
        <div className="sammlungen">{[0, 1, 2].map((i) => <div key={i} className="sammlung platzhalter" />)}</div>
      ) : liste.length === 0 ? (
        <div className="leer">
          <strong>Noch keine Sammlungen</strong>
          Leg die erste an, Seiten mit Bildern kommen danach dazu.
          <div><Link to="/neu" className="knopf primaer">Neue Sammlung</Link></div>
        </div>
      ) : (
        <>
          <p className="muted unterzeile">{liste.length === 1 ? '1 Sammlung' : `${liste.length} Sammlungen`}, zuletzt geänderte zuerst.</p>
          <div className="sammlungen">{liste.map((b) => <SammlungKarte key={b.id} s={b} />)}</div>
        </>
      )}
    </main>
  );
}
