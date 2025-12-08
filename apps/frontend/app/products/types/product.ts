export interface Product {
  id: number;
  name: string;
  price: number;
  image_url: string;
  description: string;
  category: string;
  stock: number;
  created_at: string;
  updated_at: string;
}

export interface ProductsResponse {
  products: Product[];
  count: number;
}