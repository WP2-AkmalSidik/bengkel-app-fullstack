import { ApiError, ApiResponse } from "@/types/api";

const BASE_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1";

type FetchOptions = RequestInit & {
  params?: Record<string, string | number | undefined>;
};

export async function fetchApi<T>(endpoint: string, options: FetchOptions = {}): Promise<T> {
  const { params, ...init } = options;

  let url = `${BASE_URL}${endpoint}`;
  if (params) {
    const searchParams = new URLSearchParams();
    Object.entries(params).forEach(([key, value]) => {
      if (value !== undefined && value !== null) {
        searchParams.append(key, String(value));
      }
    });
    const queryString = searchParams.toString();
    if (queryString) {
      url += `?${queryString}`;
    }
  }

  const headers = {
    "Content-Type": "application/json",
    ...init.headers,
  };

  const response = await fetch(url, {
    ...init,
    headers,
  });

  const data = await response.json();

  if (!response.ok) {
    const errorData = data as ApiError;
    throw new Error(errorData.error?.message || "An unexpected error occurred");
  }

  // Handle { success: true, data: ... } wrapper
  const successData = data as ApiResponse<T>;
  if (!successData.success) {
      throw new Error(successData.message || "Request failed");
  }

  // Return the data directly or the whole object if needed. 
  // Based on your preference, returning data is usually cleaner for the consumer.
  return successData.data as T; 
}

// Helper to get full response with meta if needed
export async function fetchApiWithMeta<T>(endpoint: string, options: FetchOptions = {}): Promise<ApiResponse<T>> {
    const { params, ...init } = options;
  
    let url = `${BASE_URL}${endpoint}`;
    if (params) {
      const searchParams = new URLSearchParams();
      Object.entries(params).forEach(([key, value]) => {
        if (value !== undefined && value !== null) {
          searchParams.append(key, String(value));
        }
      });
      const queryString = searchParams.toString();
      if (queryString) {
        url += `?${queryString}`;
      }
    }
  
    const headers = {
      "Content-Type": "application/json",
      ...init.headers,
    };
  
    const response = await fetch(url, {
      ...init,
      headers,
    });
  
    const data = await response.json();
  
    if (!response.ok) {
      const errorData = data as ApiError;
      throw new Error(errorData.error?.message || "An unexpected error occurred");
    }
  
    return data as ApiResponse<T>;
  }
