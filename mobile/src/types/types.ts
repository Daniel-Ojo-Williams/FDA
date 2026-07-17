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