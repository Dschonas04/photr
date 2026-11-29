import type { AuthResponse, Page, Scrapbook, SammlungEingabe, SeitenEingabe, User } from '../types';

// Ein Fehler mit der Meldung des Servers. Die Oberfläche zeigt sie so, wie sie
// kommt: der Server formuliert sie bereits für Menschen.
export class ApiFehler extends Error {
  constructor(message: string, public status: number) {
    super(message);
  }
}

const SCHLUESSEL = 'token';
export const token = {
  lesen: () => {
    try { return localStorage.getItem(SCHLUESSEL); } catch { return null; }
  },
  setzen: (t: string | null) => {
    try { t ? localStorage.setItem(SCHLUESSEL, t) : localStorage.removeItem(SCHLUESSEL); } catch { /* privat */ }
  },
};

// Abgelaufene Anmeldung: die App meldet sich ab und schickt zur Anmeldung.
export const ABGEMELDET = 'photr:abgemeldet';

async function anfrage<T>(pfad: string, init: RequestInit = {}): Promise<T> {
  const koepfe = new Headers(init.headers);
  const t = token.lesen();
  if (t) koepfe.set('Authorization', `Bearer ${t}`);
  if (init.body && !(init.body instanceof FormData)) koepfe.set('Content-Type', 'application/json');
  let antwort: Response;
  try {
    antwort = await fetch('/api' + pfad, { ...init, headers: koepfe });
  } catch {
    throw new ApiFehler('Der Server ist nicht erreichbar.', 0);
  }
  if (antwort.status === 204) return undefined as T;
  const rumpf = await antwort.json().catch(() => null);
  if (!antwort.ok) {
    if (antwort.status === 401 && t) {
      token.setzen(null);
      window.dispatchEvent(new Event(ABGEMELDET));
    }
    throw new ApiFehler(rumpf?.error || `Anfrage fehlgeschlagen (${antwort.status})`, antwort.status);
  }
  return rumpf as T;
}

const json = (methode: string, daten: unknown): RequestInit => ({ method: methode, body: JSON.stringify(daten) });

export const auth = {
  status: () => anfrage<{ registrierung: boolean }>('/auth/status'),
  register: (d: { username: string; email: string; password: string }) => anfrage<AuthResponse>('/auth/register', json('POST', d)),
  login: (d: { email: string; password: string }) => anfrage<AuthResponse>('/auth/login', json('POST', d)),
  me: () => anfrage<User>('/auth/me'),
};

export const scrapbooks = {
  list: () => anfrage<Scrapbook[]>('/scrapbooks'),
  listPublic: () => anfrage<Scrapbook[]>('/public/scrapbooks'),
  get: (id: number) => anfrage<Scrapbook>(`/scrapbooks/${id}`),
  create: (d: SammlungEingabe) => anfrage<Scrapbook>('/scrapbooks', json('POST', d)),
  update: (id: number, d: SammlungEingabe) => anfrage<Scrapbook>(`/scrapbooks/${id}`, json('PUT', d)),
  delete: (id: number) => anfrage<void>(`/scrapbooks/${id}`, { method: 'DELETE' }),
  order: (id: number, ids: number[]) => anfrage<void>(`/scrapbooks/${id}/order`, json('PUT', { ids })),
};

export const pages = {
  list: (id: number) => anfrage<Page[]>(`/scrapbooks/${id}/pages`),
  create: (id: number, d: SeitenEingabe) => anfrage<Page>(`/scrapbooks/${id}/pages`, json('POST', d)),
  update: (id: number, seite: number, d: SeitenEingabe) => anfrage<Page>(`/scrapbooks/${id}/pages/${seite}`, json('PUT', d)),
  delete: (id: number, seite: number) => anfrage<void>(`/scrapbooks/${id}/pages/${seite}`, { method: 'DELETE' }),
};

export const bilder = {
  hochladen: (datei: File) => {
    const form = new FormData();
    form.append('datei', datei);
    return anfrage<{ url: string }>('/bilder', { method: 'POST', body: form });
  },
};

export const meldung = (e: unknown) => (e instanceof Error ? e.message : 'Etwas ist schiefgegangen.');
