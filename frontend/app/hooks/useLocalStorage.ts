'use client';

import { useEffect, useState } from 'react';

type StorageSerializer<T> = {
  read: (value: string | null) => T;
  write: (value: T) => string;
};

const defaultSerializer: StorageSerializer<string> = {
  read: (value) => value ?? '',
  write: (value) => value
};

export function useLocalStorage(key: string, initialValue: string): [string, (value: string) => void] {
  const [storedValue, setStoredValue] = useState<string>(() => {
    if (typeof window === 'undefined') {
      return initialValue;
    }
    try {
      const item = window.localStorage.getItem(key);
      return item ?? initialValue;
    } catch (error) {
      console.warn('localStorage read failed', error);
      return initialValue;
    }
  });

  useEffect(() => {
    try {
      window.localStorage.setItem(key, defaultSerializer.write(storedValue));
    } catch (error) {
      console.warn('localStorage write failed', error);
    }
  }, [key, storedValue]);

  return [storedValue, setStoredValue];
}

export function useLocalStorageJson<T>(key: string, initialValue: T): [T, (value: T) => void] {
  const readValue = (value: string | null) => {
    if (!value) return initialValue;
    try {
      return JSON.parse(value) as T;
    } catch (error) {
      console.warn('localStorage parse failed', error);
      return initialValue;
    }
  };

  const writeValue = (value: T) => JSON.stringify(value);

  const [storedValue, setStoredValue] = useState<T>(() => {
    if (typeof window === 'undefined') {
      return initialValue;
    }
    try {
      const item = window.localStorage.getItem(key);
      return readValue(item);
    } catch (error) {
      console.warn('localStorage read failed', error);
      return initialValue;
    }
  });

  useEffect(() => {
    try {
      window.localStorage.setItem(key, writeValue(storedValue));
    } catch (error) {
      console.warn('localStorage write failed', error);
    }
  }, [key, storedValue]);

  return [storedValue, setStoredValue];
}
