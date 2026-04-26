export interface Article {
  id: number;
  title: string;
  slug: string;
  content: string;
  excerpt: string;
  coverImage?: string;
  status: 'draft' | 'published';
  category: Category;
  tags: Tag[];
  viewCount: number;
  publishedAt?: Date;
  createdAt: Date;
  updatedAt: Date;
  seoTitle?: string;
  seoDescription?: string;
  aiSummary?: string;
  keyTakeaways?: string[];
  entityKeywords?: string[];
  faqItems?: FAQItem[];
  contentOutline?: ContentOutline;
}

export interface Category {
  id: number;
  name: string;
  slug: string;
  description?: string;
  icon?: string;
  order: number;
}

export interface Tag {
  id: number;
  name: string;
  slug: string;
}

export interface NavItem {
  id: number;
  label: string;
  path: string;
  icon?: string;
  order: number;
  status: 'active' | 'inactive';
  parentId?: number;
  type: 'link' | 'category' | 'page';
  children?: NavItem[];
}

export interface FooterConfig {
  id: number;
  brandName: string;
  brandLogo?: string;
  brandDesc?: string;
  copyright: string;
  icpNumber?: string;
  policeNumber?: string;
  socialLinks: SocialLink[];
  columns: FooterColumn[];
}

export interface SocialLink {
  name: string;
  url: string;
  icon?: string;
}

export interface FooterColumn {
  id: number;
  title: string;
  order: number;
  links: FooterLink[];
}

export interface FooterLink {
  title: string;
  url: string;
  icon?: string;
}

export interface NavType {
  id: number;
  name: string;
  slug: string;
  description?: string;
  icon?: string;
  color?: string;
  order: number;
  links: NavLink[];
}

export interface NavLink {
  id: number;
  title: string;
  description?: string;
  url: string;
  logo?: string;
  navTypeId: number;
  status: 'active' | 'inactive';
  order: number;
}

export interface FAQItem {
  question: string;
  answer: string;
}

export interface ContentOutline {
  title: string;
  sections: OutlineSection[];
}

export interface OutlineSection {
  heading: string;
  level: number;
}

export interface User {
  id: number;
  username: string;
  email: string;
  nickname?: string;
  avatar?: string;
  role: 'admin' | 'editor';
  status: 'active' | 'inactive';
}

export interface LoginRequest {
  username: string;
  password: string;
}

export interface LoginResponse {
  token: string;
  expiresAt: number;
  user: User;
}

export interface ApiResponse<T> {
  code: number;
  message: string;
  data?: T;
  meta?: {
    page: number;
    pageSize: number;
    total: number;
    totalPages: number;
  };
}

export type ContentStatus = 'draft' | 'published';
export type UserRole = 'admin' | 'editor';
export type NavItemType = 'link' | 'category' | 'page';
export type NavItemStatus = 'active' | 'inactive';
