import { View, Text, ActivityIndicator } from 'react-native'
import React, { useState } from 'react'
import { useAuth } from '@/context/auth-context';
import { Redirect } from 'expo-router';
import { UserRole } from '@/types/types';

const index = () => {
    const { user, isLoading } = useAuth()!;

    if (isLoading) return null;

    if (!user) return <Redirect href="/login" />

    if (user.role === UserRole.RESTAURANT_OWNER) {
        return <Redirect href="/(owner)/(index)" />
    }

  return (
    <Redirect href="/login" />
  )
}

export default index