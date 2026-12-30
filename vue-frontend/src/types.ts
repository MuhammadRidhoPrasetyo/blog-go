export interface User {
  id: number,
  name: string,
  email: string,
}

export interface Category {
  id: number,
  name: string,
}

export interface Tag {
  id: number,
  name: string,
}

export interface Article {
  id: number,
  title: string,
  content: string,
  category_id: number,
  category?: Category,
  tags?: Tag[],
  user_id?: number,
  created_at?: string
}

export interface ArticleInput {
  title: string,
  content: string,
  category_id: number
  tag_ids: number[]
}

export interface LoginResponse {
  token: string,
  token_type: string,
  expires_at: string,
  user: User
}

export const demoMode = import.meta.env.VITA_DATA_MODE !== 'go'
