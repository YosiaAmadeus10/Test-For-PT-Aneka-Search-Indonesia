function faktorial(n: number): number {
  if (n === 0 || n === 1) return 1;
  let hasil = 1;
  for (let i = 2; i <= n; i++) {
    hasil *= i;
  }
  return hasil;
}

function f(n: number): number {
  const faktor = faktorial(n);
  const angkaPenyebut = Math.pow(2, n);
  const hasil = faktor / angkaPenyebut;
  return Math.ceil(hasil);
}

console.log(f(0));
console.log(f(1));
console.log(f(5));
console.log(f(10));
