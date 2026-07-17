import { api } from "@/lib/axios"
import { HealthCheckResponse } from "@/types/types"
import { useQuery } from "@tanstack/react-query"
import { ActivityIndicator, StyleSheet, Text, View } from "react-native"

export default function HomeScreen() {
  const { data, error, isLoading } = useQuery<HealthCheckResponse>({
    queryKey: ["health"],
    queryFn: () => api.get("/health").then((resp) => resp.data)
  });

  return (
  <View style={styles.container}>
    <Text style={styles.title}>Food Delivery</Text>
    <Text style={styles.subtitle}>Connection Test</Text>

    {
      isLoading && <ActivityIndicator size={"large"} color="#ff6b35"/>
    }

    {
      (data && !error) && (
        <View style={styles.statusBox}>
          <Text style={styles.statusText}>Api Status: {data.status}</Text>
          <Text style={styles.statusTimestamp}>{new Date(data.timestamp).toLocaleString()}</Text>
        </View>
      )
    }

    {
      error && (
        <View style={styles.errorBox}>
          <Text style={styles.errorText}>Could not reach the API. Is the server running?</Text>
        </View>
      )
    }
  </View>
  )
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    alignItems: "center",
    justifyContent: "center"
  },
  title: {
    fontSize: 32,
    fontWeight: "600",
    marginBottom: 5
  },
  subtitle: {
    color: "#999",
    marginBottom: 30
  },
  statusBox: {
    backgroundColor: "#f0fff4",
    width: "100%",
    alignItems: "center",
    padding: 20,
  },
  statusText: {
    fontSize: 15,
    fontWeight: "600",
    marginBottom: 10
  },
  statusTimestamp: {
    fontSize: 14,
    color: "#666"
  },
  errorBox: {
    backgroundColor: "#fff5f5",
    width: "100%",
    padding: 20,
  },
  errorText: {
    textAlign: "center",
    lineHeight: 22,
    color: "#e53e3e"
  }
})