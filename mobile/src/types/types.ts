export interface HealthCheckResponse {
  status: string;
  timestamp: Date;
}

export enum UserRole {
  CUSTOMER = "CUSTOMER",
  RESTAURANT_OWNER = "RESTAURANT_OWNER",
  DRIVER = "DRIVER",
}

type e = {
  [K in UserRole]: K
}

export class CustomError extends Error {
  constructor(message: string) {
    super(message)
  }
}

export const UserRoleLabels = Object.keys(UserRole).map((r) => ({ role: r, label: r.replace(/\_/g, " ").toLowerCase().replace(/\b\w/g, (c) => c.toUpperCase()) })) as { role: UserRole, label: string }[]

export interface User {
  id: string;
  email: string;
  first_name: string;
  last_name: string;
  role: UserRole;
  password: string;
  is_online: boolean;
  created_at?: Date | null;
  updated_at?: Date | null;
}

export interface LoginRequestDto {
  email: string;
  password: string;
}

export interface LoginResponseDto {
  user: User;
  access_token: string;
}

export interface RegisterRequestDto {
  email: string;
  password: string;
  role: UserRole;
  first_name: string;
  last_name: string;
}

export interface MyRestaurantResponse {
  id: string;
  owner_id: string;
  name: string;
  description: string;
  address: string;
  cuisine_type: string;
  is_open: boolean;
  image_url: string;
  rating: number;
  created_at: string;
  updated_at: string;
}

export interface CloudinaryUploadResponse {
  api_key: string;
  asset_folder: string;
  asset_id: string;
  bytes: number;
  created_at: string;
  display_name: string;
  etag: string;
  format: string;
  height: number;
  original_filename: string;
  placeholder: boolean;
  public_id: string;
  resource_type: string;
  secure_url: string;
  signature: string;
  tags: string[];
  type: string;
  url: string;
  version: number;
  version_id: string;
  width: number;
}

export interface CreateRestaurantDto {
  name: string;
  description?: string;
  address: string;
  cuisine_type?: string;
  image_url?: string;
}

export interface UpdateRestaurantDto {
  name?: string | null;
  description?: string | null;
  address?: string | null;
  cuisine_type?: string | null;
  image_url?: string | null;
  is_open?: boolean | null;
}