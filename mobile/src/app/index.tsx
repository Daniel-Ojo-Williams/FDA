import { View, Text } from 'react-native'
import React, { useState } from 'react'
import { useAuth } from '@/context/auth-context';
import { Redirect } from 'expo-router';

const index = () => {
    const { user, isLoading } = useAuth()!;

    if (isLoading) return null;

    if (!user) return <Redirect href="/login" />

  return (
    <Redirect href="/login" />
  )
}

export default index