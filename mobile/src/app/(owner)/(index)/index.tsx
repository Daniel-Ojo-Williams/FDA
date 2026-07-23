import { ActivityIndicator, Pressable, StyleSheet, Text, View } from "react-native";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/axios";
import { MyRestaurantResponse } from "@/types/types";
import { useEffect } from "react";
import { Redirect, router } from "expo-router";

export default function RestaurantOwnerHome() {
    const queryClient = useQueryClient();
    const { data: restaurant, isLoading, isRefetching,  } = useQuery<MyRestaurantResponse | null>({
        queryKey: ['my-restaurant'],
        queryFn: () => api.get<{ data: MyRestaurantResponse }>("/restaurants/me").then((res) => res.data?.data ?? null)
    })

    const { mutate: toggleOpen } = useMutation({
        mutationFn: () => api.patch(`/restaurants/${restaurant?.id}`, { is_open: !restaurant?.is_open }),
        onSuccess: () => queryClient.invalidateQueries({ queryKey: ['my-restaurant'] })
    })

    if (isLoading || isRefetching) {
        return (
            <View style={styles.container}>
                <ActivityIndicator size="large" color={"#FF6B35"} />
            </View>
        )
    }

    if (!restaurant) return <Redirect href={"/(owner)/(index)/create-restaurant"} />

    return (
        <View style={styles.container}>
            <Text style={styles.name}>{restaurant?.name}</Text>
            <Pressable style={[styles.toggleButton, restaurant?.is_open && { backgroundColor: "green" }]} onPress={() => toggleOpen()} disabled={isLoading}>
                <Text style={styles.toggleText}>{restaurant?.is_open ? 'Open - Click to Close' : 'Closed - Click to Open'}</Text>
            </Pressable>
            <Pressable style={styles.toggleButton} onPress={() => router.navigate('/(owner)/(index)/edit-restaurant')}>
                <Text style={styles.toggleText}>Edit Restaurant</Text>
            </Pressable>
        </View>
    )
}

const styles = StyleSheet.create({
    container: {
        flex: 1,
        alignItems: 'center',
        justifyContent: 'center'
    },
    name: {
        fontSize: 25
    },
    toggleButton: {
        backgroundColor: "#FF6B35",
        padding: 15,
        marginVertical: 10,
        borderRadius: 10
    },
    toggleText: {
        color: "#fff",
        fontWeight: "700"
    },

})