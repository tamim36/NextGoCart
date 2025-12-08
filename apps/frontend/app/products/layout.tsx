export default function ProductsLayout({ children }: { children: React.ReactNode }) {
  return (
    <div>
      <h1 className="text-2xl font-bold text-center my-4">ALL PRODUCTS ARE HERE 🔥</h1>
      {children}
    </div>
  );
}