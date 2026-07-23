import { Stack } from "expo-router";
import * as react from "react"

export default function OwnerHomeLayout() {
    return (
        <Stack screenOptions={{ headerShown: false }}>
            <Stack.Screen name="create-restaurant" options={{ animation: "none" }}/>
        </Stack>
    )
}