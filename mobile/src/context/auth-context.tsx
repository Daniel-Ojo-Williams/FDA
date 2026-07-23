import { CustomError, RegisterRequestDto, User } from "@/types/types";
import { createContext, useContext, useEffect, useState } from "react";
import { deleteToken, getToken, saveToken } from "../lib/auth";
import { api } from "../lib/axios";
import { AxiosError } from "axios";

interface AuthContextType {
    user: User | null;
    isLoading: boolean;
    login: (email: string, password: string) => Promise<void>;
    register: (data: RegisterRequestDto) => Promise<void>;
    logout: () => Promise<void>;
}

const AuthContext = createContext<AuthContextType | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
    const [user, setUser] = useState(null);
    const [isLoading, setIsLoading] = useState(true);

    async function checkExistingSession() {
        try {
            const token = await getToken();
            console.log(token)
            if (token) {
                const res = await api.get("/users/me");
                setUser(res.data.data);
            }   
        } catch (error) {
            await deleteToken();
        } finally {
            setIsLoading(false);
        }
    }

    useEffect(() => {
        checkExistingSession();
    }, [])

    async function login(email: string, password: string) {
        try {
            const res = await api.post('/auth/login', { email, password });
            await saveToken(res.data.data.access_token);
            setUser(res.data.data.user);
        } catch (error) {
            let err: unknown;
            if (error instanceof AxiosError) {
                const errMessage = error.response?.data.message
                if (!errMessage) throw error;
                throw new CustomError(errMessage);
            }
            throw error;
        } finally {
            setIsLoading(false);
        }
    }

    async function register(data:RegisterRequestDto) {
        setIsLoading(true)
        try {
            const res = await api.post('/auth/register', data);
            await saveToken(res.data.data.access_token);
            setUser(res.data.data.user);
        } catch (error) {
            if (error instanceof AxiosError) {
                const errMessage = error.response?.data.message
                if (!errMessage) throw error;
                throw new CustomError(errMessage);
            }
            throw error;
        } finally {
            setIsLoading(false);
        }
    }

    async function logout() {
        setUser(null);
        await deleteToken();
    }

    return (
      <AuthContext.Provider
        value={{ user, isLoading, login, register, logout }}
      >
        {children}
      </AuthContext.Provider>
    );
}

export function useAuth() {
    return useContext(AuthContext);
}