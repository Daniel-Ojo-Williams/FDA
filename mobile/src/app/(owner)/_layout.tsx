import { NativeTabs } from "expo-router/unstable-native-tabs";

export default function RestaurantOwnerLayout() {
    
    return (
    <NativeTabs>
        <NativeTabs.Trigger name="(index)">
            <NativeTabs.Trigger.Label>Home</NativeTabs.Trigger.Label>
            <NativeTabs.Trigger.Icon
            md={"local_shipping"}
            sf={"shippingbox.fill"}
            ></NativeTabs.Trigger.Icon>
        </NativeTabs.Trigger>

        <NativeTabs.Trigger name="menu">
            <NativeTabs.Trigger.Label>Menu</NativeTabs.Trigger.Label>
            <NativeTabs.Trigger.Icon
            md={"restaurant_menu"}
            sf={"menucard.fill"}
            ></NativeTabs.Trigger.Icon>
        </NativeTabs.Trigger>

        <NativeTabs.Trigger name="analytics">
            <NativeTabs.Trigger.Label>Analytics</NativeTabs.Trigger.Label>
            <NativeTabs.Trigger.Icon
            md={"bar_chart"}
            sf={"chart.bar.xaxis"}
            ></NativeTabs.Trigger.Icon>
        </NativeTabs.Trigger>

        <NativeTabs.Trigger name="profile">
            <NativeTabs.Trigger.Label>Profile</NativeTabs.Trigger.Label>
            <NativeTabs.Trigger.Icon
            md={"account_circle"}
            sf={"person.crop.circle.fill"}
            ></NativeTabs.Trigger.Icon>
        </NativeTabs.Trigger>
    </NativeTabs>
    )
} 