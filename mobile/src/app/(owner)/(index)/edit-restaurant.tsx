import { ActivityIndicator, Alert, Image, Pressable, StyleSheet, Text, TextInput, View } from 'react-native'
import React, { useEffect, useState } from 'react'
import { SafeAreaView } from 'react-native-safe-area-context'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/lib/axios';
import { File } from 'expo-file-system';
import * as ImagePicker from "expo-image-picker";
import { CloudinaryUploadResponse, MyRestaurantResponse, UpdateRestaurantDto } from '@/types/types';
import { Redirect, router } from 'expo-router';
import { AxiosError } from 'axios';

const EditRestaurant = () => {
  const [name, setName] = useState("");
  const [imageUrl, setImageUrl] = useState("");
  const [image, setImage] = useState("");
  const [pickingImage, setPickingImage] = useState(false);
  const [cuisineType, setCuisineType] = useState("");
  const [description, setDescription] = useState("");
  const [address, setAddress] = useState("");
  const [isUploading, setIsUploading] = useState(false);

  const [initialData, setInitialData] = useState<MyRestaurantResponse | null>();

  const queryClient = useQueryClient();

  const {
    data: restaurant,
    isLoading,
    isRefetching,
  } = useQuery<MyRestaurantResponse | null>({
    queryKey: ["my-restaurant"],
    queryFn: () =>
      api
        .get<{ data: MyRestaurantResponse }>("/restaurants/me")
        .then((res) => res.data?.data ?? null),
  });

  const { mutateAsync: editRestaurant, isPending } = useMutation({
    mutationFn: (data: UpdateRestaurantDto & { id: string }) =>
      {
        const { id, ...rest } = data;
        return api.patch(`/restaurants/${id}`, rest)
      },
      onSuccess: () => {
        queryClient.invalidateQueries({ queryKey: ['my-restaurant'] })
        router.replace("/(owner)/(index)");
      }
  });

  useEffect(() => {
    if (restaurant) {
      setInitialData(restaurant)

      setImageUrl(restaurant.image_url);
      setCuisineType(restaurant.cuisine_type);
      setAddress(restaurant.address);
      setDescription(restaurant.description);
      setName(restaurant.name);
    }
  }, [restaurant]);

  const hasNotChanged =
    initialData?.address === address &&
    initialData?.cuisine_type === cuisineType &&
    initialData?.description === description &&
    initialData?.name === name &&
    image === "";

  if (isLoading || isRefetching) {
    return (
        <View style={styles.container}>
            <ActivityIndicator size="large" color={"#FF6B35"} />
        </View>
    )
  }

  if (!restaurant) return <Redirect href={"/(owner)/(index)/create-restaurant"} />

  async function handleSubmit() {
    try {
      if (hasNotChanged) {
        Alert.alert("Error", "Make changes before saving changes.")
      }
  
      if (image) await uploadImage()
      await editRestaurant({
        ...(name !== initialData?.name && { name }),
        ...(address !== initialData?.address && { address }),
        ...(cuisineType !== initialData?.cuisine_type && {cuisine_type: cuisineType}),
        ...(description !== initialData?.description && {description}),
        ...(imageUrl !== initialData?.image_url && {image_url: imageUrl}),
        id: restaurant!.id
      })
    } catch (error) {
      Alert.alert("Error", "Something went wrong.")
    }

  }

  async function uploadImage() {
    setIsUploading(true)
    try {
      const res = await api.post<{
        data: { signature: string; timestamp: string };
      }>("/upload-signature", { folder: "restaurant" });
      const data = res.data.data;
  
      const form = new FormData();    
      form.append("signature", data.signature);
      form.append("timestamp", data.timestamp);
      form.append("api_key", "864462186616573");
      form.append("folder", "restaurant");
      form.append("file", new File(image));
  
      const result = await fetch("https://api.cloudinary.com/v1_1/de3sel97w/image/upload", { method: "POST", body: form });
      const resp = await result.json() as CloudinaryUploadResponse;
      setImageUrl(resp.secure_url);
    } catch (error) {
      Alert.alert("Error", "Failed to upload image")
    } finally {
      setIsUploading(false);
    }

  }

  async function pickImage() {
    setPickingImage(true)
    try {
      const permissionResult = await ImagePicker.requestMediaLibraryPermissionsAsync();
  
      if (!permissionResult.granted) {
        Alert.alert("Permission required", "Permissions to access the media library is required.");
        return;
      }
  
      let result = await ImagePicker.launchImageLibraryAsync({
        mediaTypes: ["images"],
        allowsEditing: true,
        aspect: [4, 3],
        quality: 1
      })
  
      if (result.canceled) return;
  
      setImage(result.assets[0].uri);
    } catch (error) {
      Alert.alert('Failed', 'Could not pick image')
    } finally {
      setPickingImage(false);
    }
  }

  return (
    <SafeAreaView edges={["top"]} style={styles.container}>
      <Text style={styles.header}>Edit Restaurant</Text>
      <Pressable style={styles.imageContainer} onPress={() => pickImage()}>
        {
          image || restaurant?.image_url ? <Image
          style={styles.image}
          source={{
            uri: image || restaurant.image_url,
          }}
          resizeMode="cover"
        /> : <Text>{pickingImage ? 'Loading...' : 'Tap to upload image'}</Text>
        }
        
      </Pressable>
      <View style={styles.inputContainer}>
        <TextInput
          placeholder="Restaurant name"
          autoCapitalize="sentences"
          style={styles.inputBox}
          value={name}
          onChangeText={(e) => setName(e)}
        />
        <TextInput
          placeholder="Description"
          autoCapitalize="sentences"
          style={styles.inputBox}
          multiline
          value={description}
          onChangeText={(e) => setDescription(e)}
        />
        <TextInput
          placeholder="Address"
          autoCapitalize="sentences"
          style={styles.inputBox}
          value={address}
          onChangeText={(e) => setAddress(e)}
        />
        <TextInput
          placeholder="Cuisine Type"
          autoCapitalize="sentences"
          style={styles.inputBox}
          value={cuisineType}
          onChangeText={(e) => setCuisineType(e)}
        />
      </View>
      <Pressable style={[styles.loginButton, hasNotChanged && { opacity: .5 }]} onPress={() => handleSubmit()}>
        { isPending || isUploading ? <ActivityIndicator size={"small"} color={"#fff"} /> : <Text style={[styles.loginText]}>Save Changes</Text> }
      </Pressable>
    </SafeAreaView>
  );
}

export default EditRestaurant

const styles = StyleSheet.create({
  container: {
    flex: 1,
    paddingHorizontal: 20
  },
  header: {
    fontSize: 20,
    fontWeight: "700",
    textAlign: "center",
    marginBottom: 10
  },
  imageContainer: {
    height: 200,
    width: "100%",
    borderRadius: 10,
    overflow: "hidden",
    alignItems: "center",
    justifyContent: "center",
    borderColor: "#ddd",
    borderWidth: .8
  },
  image: {
    height: "100%",
    width: "100%"
  },
  inputContainer: {
    marginTop: 10,
    gap: 10
  },
  inputBox: {
    borderWidth: 1,
    padding: 16,
    borderRadius: 10,
    borderColor: "#ddd",
    color: "#4e4e4e",
  },
  loginButton: {
    backgroundColor: "#FF6B35",
    padding: 16,
    borderRadius: 10,
    alignItems: "center",
    marginTop: 10
  },
  loginText: {
    fontWeight: "700",
    color: "#fff"
  }
})