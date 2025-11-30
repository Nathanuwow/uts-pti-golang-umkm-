// ===============================
// GLOBAL VARIABEL
// ===============================
let products = [];
let cart = JSON.parse(sessionStorage.getItem("cart")) || [];
let currentUser = JSON.parse(sessionStorage.getItem("user")) || null;

// ===============================
// LOGOUT
// ===============================
const logoutBtn = document.getElementById("logout-btn");
if (logoutBtn) {
    logoutBtn.addEventListener("click", () => {
        sessionStorage.clear();
        window.location.href = "/login";
    });
}

// ===============================
// FETCH PRODUK DARI BACKEND
// ===============================
function fetchProducts() {
    fetch('/api/products')
        .then(res => res.json())
        .then(data => {
            // Standarisasi properti sesuai database
            products = data.map(p => ({
                id: p.id,
                name: p.name,
                price: p.price,
                category: p.category,
                inventory: p.inventory,
                image: p.image,
                description: p.description
            }));
            displayProducts(products);
            displayCart();
        })
        .catch(err => console.error("Fetch produk gagal:", err));
}

// ===============================
// DISPLAY PRODUK
// ===============================
function displayProducts(productList) {
    const container = document.getElementById("product-list");
    container.innerHTML = "";

    productList.forEach(p => {
        const col = document.createElement("div");
        col.className = "col-md-4 mb-3";

        col.innerHTML = `
            <div class="card product-card h-100">
                <img src="/static/images/${p.image}" class="card-img-top" alt="${p.name}">
                <div class="card-body d-flex flex-column">
                    <h5 class="card-title">${p.name}</h5>
                    <p class="card-text">Harga: Rp ${p.price.toLocaleString()}</p>
                    <p class="card-text">Kategori: ${p.category}</p>
                    <p class="card-text">${p.description || ""}</p>
                    <button class="btn btn-primary mt-auto add-cart-btn" data-id="${p.id}">Tambah ke Keranjang</button>
                </div>
            </div>
        `;
        container.appendChild(col);
    });

    // Event listener tombol tambah ke keranjang
    document.querySelectorAll(".add-cart-btn").forEach(btn => {
        btn.addEventListener("click", () => {
            if (!currentUser) {
                alert("Silakan login terlebih dahulu!");
                window.location.href = "/login";
                return;
            }
            const id = parseInt(btn.dataset.id);
            const product = products.find(p => p.id === id);
            if (!product) return;

            // Tambah ke sessionStorage dan tampilkan di cart
            cart.push(product);
            sessionStorage.setItem("cart", JSON.stringify(cart));
            displayCart();

            // Simpan ke database backend
            fetch("/api/carts", {
                method: "POST",
                headers: { "Content-Type": "application/x-www-form-urlencoded" },
                body: `user_id=${currentUser.id}&product_id=${product.id}&quantity=1`
            }).catch(err => console.error("Tambah ke DB gagal:", err));
        });
    });
}

// ===============================
// DISPLAY KERANJANG
// ===============================
function displayCart() {
    const cartDiv = document.getElementById("cart");
    const totalSpan = document.getElementById("total");
    const commissionSpan = document.getElementById("commission");
    const checkoutBtn = document.getElementById("checkout-btn");

    cartDiv.innerHTML = "";
    let total = 0;

    cart.forEach((item, index) => {
        total += item.price;
        const div = document.createElement("div");
        div.className = "cart-item d-flex justify-content-between align-items-center mb-2";

        div.innerHTML = `
            <span>${item.name} - Rp ${item.price.toLocaleString()}</span>
            <button class="btn btn-danger btn-sm remove-btn" data-index="${index}">Hapus</button>
        `;
        cartDiv.appendChild(div);
    });

    totalSpan.textContent = total.toLocaleString();
    commissionSpan.textContent = (total * 0.05).toLocaleString();
    checkoutBtn.style.display = cart.length > 0 ? "block" : "none";

    // Event listener tombol hapus
    document.querySelectorAll(".remove-btn").forEach(btn => {
        btn.addEventListener("click", () => {
            const index = parseInt(btn.dataset.index);
            const item = cart[index];
            cart.splice(index, 1);
            sessionStorage.setItem("cart", JSON.stringify(cart));
            displayCart();

            // Hapus dari database backend
            fetch(`/api/carts/${item.id}`, { method: "DELETE" })
                .catch(err => console.error("Hapus dari DB gagal:", err));
        });
    });
}

// ===============================
// SEARCH PRODUK
// ===============================
const searchInput = document.getElementById("search");
if (searchInput) {
    searchInput.addEventListener("input", function () {
        const keyword = this.value.toLowerCase();
        const filtered = products.filter(p => p.name.toLowerCase().includes(keyword));
        displayProducts(filtered);
    });
}

// ===============================
// CHECKOUT
// ===============================
const checkoutBtn = document.getElementById("checkout-btn");
const checkoutForm = document.getElementById("checkout-form");

checkoutBtn.addEventListener("click", () => {
    checkoutForm.style.display = "block";
});

document.getElementById("checkout").addEventListener("submit", (e) => {
    e.preventDefault();
    if (!currentUser) {
        alert("Silakan login terlebih dahulu!");
        window.location.href = "/login";
        return;
    }

    const paymentMethod = document.getElementById("payment-method").value;
    const address = document.getElementById("address").value;
    const total = cart.reduce((acc, item) => acc + item.price, 0);

    fetch("/api/orders", {
        method: "POST",
        headers: { "Content-Type": "application/x-www-form-urlencoded" },
        body: `user_id=${currentUser.id}&total=${total}&payment_method=${paymentMethod}&address=${address}`
    }).then(() => {
        alert("Pesanan berhasil dibuat!");
        cart = [];
        sessionStorage.setItem("cart", JSON.stringify(cart));
        displayCart();
        checkoutForm.style.display = "none";
    }).catch(err => console.error("Checkout gagal:", err));
});

// ===============================
// INISIALISASI
// ===============================
function init() {
    // Cek login
    const storedUser = sessionStorage.getItem("user");
    if (!storedUser) {
        window.location.href = "/login";
        return;
    }
    currentUser = JSON.parse(storedUser);

    fetchProducts();
}

init();
