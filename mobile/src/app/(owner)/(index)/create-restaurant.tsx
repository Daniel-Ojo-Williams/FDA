import { ActivityIndicator, Alert, Image, Pressable, StyleSheet, Text, TextInput, View } from 'react-native'
import React, { useState } from 'react'
import { SafeAreaView } from 'react-native-safe-area-context'
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { api } from '@/lib/axios';
import { File } from 'expo-file-system';
import * as ImagePicker from "expo-image-picker";
import { CloudinaryUploadResponse } from '@/types/types';
import { router } from 'expo-router';

const CreateRestaurant = () => {
  const [name, setName] = useState("");
  const [image, setImage] = useState("");
  const [pickingImage, setPickingImage] = useState(false);
  const [cuisineType, setCuisineType] = useState("");
  const [description, setDescription] = useState("");
  const [address, setAddress] = useState("");
  const [isUploading, setIsUploading] = useState(false);

  const queryClient = useQueryClient();

  const { mutate: createRestaurant, isPending } = useMutation({
    mutationFn: (data: {}) =>
      api.post("/restaurants", data),
      onSuccess: () => {
        queryClient.invalidateQueries({ queryKey: ['my-restaurant'] })
        router.replace("/(owner)/(index)");
      }
  });

  async function handleSubmit() {
    try {
      if (!name || !cuisineType || !description || !address) {
        Alert.alert("Error", "All fields are required")
        return;
      }
  
      console.log("imageUrl")
      const imageUrl = await uploadImage()
      createRestaurant({
        name,
        address,
        cuisine_type: cuisineType,
        description,
        image_url: imageUrl
      })
    } catch (error) {
      Alert.alert("Error", "Something went wrong.")
      console.error(error)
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
      return resp.secure_url;
    } catch (error) {
      console.error(error)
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
      <Text style={styles.header}>Create Restaurant</Text>
      <Pressable style={styles.imageContainer} onPress={() => pickImage()}>
        {
          image ? <Image
          style={styles.image}
          source={{
            uri: image,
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
          onChangeText={(e) => setName(e)}
        />
        <TextInput
          placeholder="Description"
          autoCapitalize="sentences"
          style={styles.inputBox}
          multiline
          onChangeText={(e) => setDescription(e)}
        />
        <TextInput
          placeholder="Address"
          autoCapitalize="sentences"
          style={styles.inputBox}
          onChangeText={(e) => setAddress(e)}
        />
        <TextInput
          placeholder="Cuisine Type"
          autoCapitalize="sentences"
          style={styles.inputBox}
          onChangeText={(e) => setCuisineType(e)}
        />
      </View>
      <Pressable style={styles.loginButton} onPress={() => handleSubmit()}>
        { isPending || isUploading ? <ActivityIndicator size={"small"} color={"#fff"} /> : <Text style={styles.loginText}>Save Changes</Text> }
      </Pressable>
    </SafeAreaView>
  );
}

export default CreateRestaurant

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