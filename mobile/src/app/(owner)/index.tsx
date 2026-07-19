import { StyleSheet, Text, View } from "react-native";

export default function RestaurantOwnerHome() {
    return (
        <View style={styles.container}>
            <Text>Owner Home</Text>
        </View>
    )
}

const styles = StyleSheet.create({
    container: {
        flexGrow: 1,
        alignItems: 'center',
        justifyContent: 'center'
    }
})