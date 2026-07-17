import { Alert, Pressable, ScrollView, StyleSheet, Text, TextInput, View } from 'react-native'
import React, { useState } from 'react'
import { api } from '@/lib/axios';
import { useAuth } from '@/context/auth-context';
import { router } from 'expo-router';
import { CustomError } from '@/types/types';



const Login = () => {
    const [email, setEmail] = useState<string>("");
    const [password, setPassword] = useState<string>("");
    // const [isLoading, setIsLoading] = useState(false);
    const { login, isLoading } = useAuth()!;

    async function handleLogin() {
        try {
            if (!email || !password) {
                Alert.alert("Error", "All fields are required.");
                return;
            }
            await login(email, password);
            Alert.alert("Success", "Logged In Successfully")
            router.push("/");
        } catch (error) {
            if (error instanceof CustomError) {
                Alert.alert("Error", error.message);
                return;
            }
            Alert.alert("Error", "Something went wrong. Please try again later.");
        }
    }

  return (
    <ScrollView contentContainerStyle={styles.container}>
      <Text style={styles.header}>Welcome back</Text>
      <View style={styles.inputContainer}>
        <TextInput
          placeholder="Email"
          keyboardType="email-address"
          style={styles.inputBox}
          autoCapitalize="none"
          onChangeText={(e) => setEmail(e)}
        />
        <TextInput
          placeholder="Password"
          keyboardType="default"
          secureTextEntry
          style={styles.inputBox}
          onChangeText={(e) => setPassword(e)}
        />
        <Pressable style={styles.button}  onPress={() => handleLogin()}>
          <Text style={styles.buttonText}>Login</Text>
        </Pressable>
        <Pressable onPress={() => router.push("/register")}>
          <Text style={styles.subText}>Don't have an account? Register</Text>
        </Pressable>
      </View>
    </ScrollView>
  );
}

export default Login

const styles = StyleSheet.create({
    container: {
        flex: 1,
        justifyContent: 'center',
        paddingHorizontal: 20
    },
    header: {
        fontWeight: "bold",
        fontSize: 25
    },
    inputContainer: {
        marginVertical: 20,
        gap: 15
    },
    inputBox: {
        borderColor: "#ddd",
        borderWidth: 1,
        borderRadius: 10,
        padding: 10,
        paddingVertical: 15,
    },
    button: {
        alignItems: 'center',
        borderRadius: 10,
        backgroundColor: '#FF6B35',
        height: 45,
        justifyContent: "center"
    },
    buttonText: {
        color: "#fff",
        fontWeight: "600"
    },
    subText: {
        textAlign: 'center',
        fontSize: 12,
        color: '#FF6B35'
    }
})