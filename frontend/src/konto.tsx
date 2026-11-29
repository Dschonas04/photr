import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from 'react';
import { ABGEMELDET, auth, token } from './api/client';
import type { AuthResponse, User } from './types';

interface Konto {
  nutzer: User | null;
  bereit: boolean;
  registrierung: boolean;
  angemeldet: (a: AuthResponse) => void;
  abmelden: () => void;
}

const Ctx = createContext<Konto>({ nutzer: null, bereit: false, registrierung: true, angemeldet: () => {}, abmelden: () => {} });

export function KontoAnbieter({ children }: { children: ReactNode }) {
  const [nutzer, setNutzer] = useState<User | null>(null);
  const [bereit, setBereit] = useState(false);
  const [registrierung, setRegistrierung] = useState(true);

  useEffect(() => {
    auth.status().then((s) => setRegistrierung(s.registrierung)).catch(() => {});
    if (!token.lesen()) { setBereit(true); return; }
    auth.me().then(setNutzer).catch(() => token.setzen(null)).finally(() => setBereit(true));
  }, []);

  useEffect(() => {
    const weg = () => setNutzer(null);
    window.addEventListener(ABGEMELDET, weg);
    return () => window.removeEventListener(ABGEMELDET, weg);
  }, []);

  const angemeldet = useCallback((a: AuthResponse) => { token.setzen(a.token); setNutzer(a.user); }, []);
  const abmelden = useCallback(() => { token.setzen(null); setNutzer(null); }, []);

  return <Ctx.Provider value={{ nutzer, bereit, registrierung, angemeldet, abmelden }}>{children}</Ctx.Provider>;
}

export const useKonto = () => useContext(Ctx);
