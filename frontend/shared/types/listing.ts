type TListing = {
  id: string
  title: string
  description: string
  price: number | null
  category: string
  status: string
  created_at: string
  updated_at: string
  deleted_at?: string | null
}

type TPaginatedListings = {
  data: TListing[]
  total: number
  total_pages: number
  page: number
  limit: number
  next_page: number | null
  prev_page: number | null
}

type TDeleteListingResponse = {
  message: string
  id: string
  status: string
  updated_at: string
  deleted_at: string | null
}

export type { TListing, TPaginatedListings, TDeleteListingResponse }
