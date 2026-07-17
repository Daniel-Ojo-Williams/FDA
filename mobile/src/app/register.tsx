import { ActivityIndicator, Alert, Pressable, ScrollView, StyleSheet, Text, TextInput, View } from 'react-native'
import React, { useState } from 'react'
import { useAuth } from '@/context/auth-context';
import { CustomError, UserRole, UserRoleLabels } from '@/types/types';
import { router } from 'expo-router';

const Register = () => {
  const [firstName, setFirstName] = useState<string>("");
  const [lastName, setLastName] = useState<string>("");
  const [email, setEmail] = useState<string>("");
  const [password, setPassword] = useState<string>("");
  const [role, setRole] = useState<UserRole>(UserRole.CUSTOMER);

  const { register, isLoading } = useAuth()!

  async function handleRegister() {
    try {
      await register({ first_name: firstName, last_name: lastName, email: email, password, role });
      Alert.alert("Success", "Register successful");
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
          placeholder="First Name"
          keyboardType="email-address"
          style={styles.inputBox}
          autoCorrect={false}
          onChangeText={(e) => setFirstName(e)}
        />
        <TextInput
          placeholder="Last Name"
          keyboardType="default"
          style={styles.inputBox}
          autoCorrect={false}
          onChangeText={(e) => setLastName(e)}
        />
        <TextInput
          placeholder="Email"
          keyboardType="email-address"
          style={styles.inputBox}
          autoCapitalize='none'
          onChangeText={(e) => setEmail(e)}
        />
        <TextInput
          placeholder="Password"
          keyboardType="default"
          secureTextEntry
          style={styles.inputBox}
          onChangeText={(e) => setPassword(e)}
        />
        <View>
          <Text style={styles.roleHeader}>I am a...</Text>
          <View style={styles.roleContainer}>
            {UserRoleLabels.map((r, i) => (
              <Pressable
                onPress={() => setRole(r.role)}
                style={[
                  styles.roleButton,
                  role === r.role && styles.activeRoleButton,
                ]}
                key={i}
              >
                <Text
                  style={[
                    styles.roleText,
                    role === r.role && styles.activeRoleText,
                  ]}
                >
                  {r.label}
                </Text>
              </Pressable>
            ))}
          </View>
        </View>
        <Pressable onPress={handleRegister} style={styles.button} disabled={isLoading}>
          {isLoading ? (
            <ActivityIndicator color={"#fff"} />
          ) : (
            <Text style={styles.buttonText}>Register</Text>
          )}
        </Pressable>
        <Pressable onPress={() => router.navigate("/login")}>
          <Text style={styles.subText}>Already have an account? Login</Text>
        </Pressable>
      </View>
    </ScrollView>
  );
}

export default Register

const styles = StyleSheet.create({
    container: {
        flexGrow: 1,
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
        height: 45,
        justifyContent: "center",
        borderRadius: 10,
        backgroundColor: '#FF6B35',
    },
    buttonText: {
        color: "#fff",
        fontWeight: "600"
    },
    subText: {
        textAlign: 'center',
        fontSize: 12,
        color: '#FF6B35'
    },
    roleHeader: {
      fontWeight: "600",
    },
    roleButton: {
      borderRadius: 10,
      borderWidth: 1,
      flex: 1,
      padding: 10,
      borderColor: "#ddd",
      justifyContent: "center",
      alignItems: "center"
    },
    activeRoleButton: {
      backgroundColor: '#FF6B35',
      borderColor: "#ff6b35"
    },
    roleText: {
      fontSize: 12,
    },
    activeRoleText: {
      color: "#fff",
      fontWeight: "700"
    },
    roleContainer: {
      flexDirection: "row",
      gap: 10,
      marginTop: 10
    }
})