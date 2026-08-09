import { QueryClient } from '@tanstack/react-query'
import { errorMessage } from '../api/errors'

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 60_000,
      retry: 1,
      refetchOnWindowFocus: false,
    },
    mutations: {
      onError: (err) => {
        console.error(errorMessage(err))
      },
    },
  },
})
