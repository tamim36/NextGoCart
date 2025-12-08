import { Product, ProductsResponse } from "./types/product";
import Image from "next/image";

export default async function Products() {
  const response = await fetch("http://localhost:8080/product");
  const data: ProductsResponse = await response.json();
  const products: Product[] = data.products;

  return (
    <div>
      {products.map((product) => (
        <div key={product.id} className="flex flex-col items-center justify-center">
          <Image src={product.image_url} alt={product.name} width={100} height={100} />
          <h2>{product.name}</h2>
          <p>{product.price}</p>
          <p>{product.description}</p>
          <p>{product.category}</p>
          <p>{product.stock}</p>
          <p>{product.created_at}</p>
          <p>{product.updated_at}</p>
        </div>
      ))}
    </div>
  );
}

// TODO: 
// 1. Add a button to add a product to the cart
// 2. Add a button to remove a product from the cart
// 3. Add a button to update the quantity of a product in the cart
// 4. Add a button to clear the cart
// 5. Add a button to checkout
// 6. Add a button to view the cart
// 7. Add a button to view the checkout page
// 8. Add a button to view the login page
// 9. Add a button to view the register page
// 10. Add a button to view the forgot password page