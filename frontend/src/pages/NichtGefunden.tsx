import { Link } from 'react-router-dom';
import { useTitel } from '../hooks/titel';

export default function NichtGefunden({ text = 'Diese Seite gibt es nicht.' }: { text?: string }) {
  useTitel('Nicht gefunden');
  return (
    <main>
      <div className="leer">
        <strong>Nicht gefunden</strong>
        {text}
        <div><Link to="/" className="knopf">Zu Entdecken</Link></div>
      </div>
    </main>
  );
}
