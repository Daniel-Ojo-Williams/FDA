import { User } from "@/types/types";
import * as SecureStore from "expo-secure-store"

const TOKEN_KEY = "auth_token";
const USER_KEY = "auth_user";

export const saveToken = (token: string) => SecureStore.setItemAsync(TOKEN_KEY, token);

export const getToken = () => SecureStore.getItemAsync(TOKEN_KEY);

export const deleteToken = () => SecureStore.deleteItemAsync(TOKEN_KEY);

export const saveUser = (user: User) => SecureStore.setItemAsync(USER_KEY, JSON.stringify(user))

export const getUser = async () => {
    const u = await SecureStore.getItemAsync(USER_KEY);

    if (!u) return null;

    return JSON.parse(u);
}