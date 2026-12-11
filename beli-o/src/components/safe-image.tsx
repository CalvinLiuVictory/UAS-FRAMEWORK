import Image from "next/image";

const BLOB = /^https:\/\/[a-z0-9-]+\.public\.blob\.vercel-storage\.com\//;
/** next/image: dioptimalkan untuk berkas lokal dan Vercel Blob, tanpa optimasi untuk sumber lain agar tidak error. */
export function optimizable(src: string): boolean { return src.startsWith("/") || BLOB.test(src); }

export function SafeImage({ src, alt, sizes, width, height, style }: { src: string; alt: string; sizes?: string; width?: number; height?: number; style?: React.CSSProperties }) {
  const unoptimized = !optimizable(src) || src.startsWith("data:");
  if (width && height) return <Image src={src} alt={alt} width={width} height={height} unoptimized={unoptimized} style={style} />;
  return <Image src={src} alt={alt} fill sizes={sizes ?? "(max-width: 700px) 50vw, 240px"} unoptimized={unoptimized} style={{ objectFit: "cover", ...style }} />;
}
