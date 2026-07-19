import { useAuth } from "@/context/auth-context";
import { Alert, Pressable, StyleSheet, Text, View } from "react-native";

export default function RestaurantOwnerProfile() {
    const authDetails = useAuth();
    if (!authDetails) return null;

    const { logout } = authDetails;
    function handleLogout() {
        Alert.alert("Lgout", "Are you sure you want to logout", )
    }
    return (
      <View style={styles.container}>
        <Pressable style={styles.logoutButton} onPress={() => logout()}>
          <Text style={styles.logoutText}>Logout</Text>
        </Pressable>
      </View>
    );
}

const styles = StyleSheet.create({
  container: {
    flexGrow: 1,
    alignItems: "center",
    justifyContent: "center",
    paddingHorizontal: 20
  },
  logoutButton: {
    alignItems: "center",
    borderRadius: 10,
    backgroundColor: "#FF6B35",
    height: 45,
    justifyContent: "center",
    width: "100%"
  },
  logoutText:{
    color: "#fff",
    fontWeight: "600"
  }
});