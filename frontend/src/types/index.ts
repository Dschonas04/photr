export interface User {
  id: number;
  username: string;
  email: string;
  created_at: string;
}

export interface Scrapbook {
  id: number;
  user_id: number;
  owner: string;
  title: string;
  description: string;
  cover_color: string;
  is_public: boolean;
  page_count: number;
  cover_image: string;
  created_at: string;
  updated_at: string;
  can_edit?: boolean;
}

export interface Page {
  id: number;
  scrapbook_id: number;
  title: string;
  content: string;
  image_url: string;
  page_order: number;
  created_at: string;
  updated_at: string;
}

export interface AuthResponse {
  token: string;
  user: User;
}

export type SammlungEingabe = Pick<Scrapbook, 'title' | 'description' | 'cover_color' | 'is_public'>;
export type SeitenEingabe = Pick<Page, 'title' | 'content' | 'image_url'>;
