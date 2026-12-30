// An intentionally broken checkout for the Vigil walkthrough.
type Cart = { items: { price: number }[], promo?: { discount: number } }

const guest: Cart = { items: [{ price: 100 }] }
const member: Cart = { ...guest, promo: { discount: 10 } }

function checkout(cart: Cart) {
  try {
    console.log("INFO checkout total", calculateTotal(cart))
  } catch (error) {
    console.error(error)
  }
}

function exerciseCheckout() {
  checkout(member)
  let remaining = 4
  const delay = 1500

  const retries = setInterval(() => {
    checkout(guest)
    if (--remaining === 0) clearInterval(retries)
  }, delay)
}

// Keep the simulated shop running so users can attach after startup.
function startShop() {
  console.log("INFO checkout ready")
  exerciseCheckout()
  setInterval(exerciseCheckout, 60000)
}

startShop()

// No promotion is a valid guest checkout.
// Expected totals are 129 for the member and 139 for the guest.
// The highlighted line below intentionally assumes a promotion exists.

export function calculateTotal(cart: Cart) {
  const subtotal = cart.items.reduce((s, i) => s + i.price, 0)
  const shipping = subtotal > 500 ? 0 : 39
  const due = subtotal + shipping - cart.promo.discount
  return Math.max(0, due)
}
