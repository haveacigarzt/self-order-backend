document.addEventListener("DOMContentLoaded", () => {
  const elements = document.querySelectorAll("[data-harga]");
  const formatter = new Intl.NumberFormat("id-ID", {
    style: "currency",
    currency: "IDR",
    maximumFractionDigits: 0,
  });
  elements.forEach((element) => {
    const harga = Number(element.dataset.harga);
    const formatted = formatter.format(harga);
    element.textContent = formatted;
  });
});

function closeCart() {
  console.log("closing cart");
  window.location.href = `/meja/${noMeja}`;
}

document.getElementById("close_cart").addEventListener("click", closeCart);
document.getElementById("add_item_cart").addEventListener("click", closeCart);

document.querySelectorAll(".edit-button").forEach((button) => {
  button.addEventListener("click", () => {
    try {
      const encoded = button.dataset.produk;
      const produk = JSON.parse(atob(encoded));
      console.log("Start");
      openAddMenu(produk);
    } catch (error) {
      console.error("Gagal membaca data produk:", error);
    }
  });
});

const modal = document.getElementById("modal_produk");
const form = document.getElementById("add_menu_form");

const closeButton = document.getElementById("button_close_modal");

const produkNama = document.getElementById("modal_produk_nama");
const produkDeskripsi = document.getElementById("modal_produk_deskripsi");
const produkHarga = document.getElementById("modal_produk_harga");
const quantityElement = document.getElementById("modal_produk_quantity");
const produkThumbnail = document.getElementById("modal_produk_image");
const quantityInput = document.getElementById("quantity_input");
const notesInput = document.getElementById("notes_input");
const hapusButton = document.getElementById("hapus_button");
const simpanButton = document.getElementById("simpan_button");

const totalQuantityElement = document.getElementById("total_quantity");
const totalAmountElement = document.getElementById("total_amount");

let selectedProduk = null;

// Format Rupiah
const formatRupiah = (harga) => {
  return new Intl.NumberFormat("id-ID", {
    style: "currency",
    currency: "IDR",
    maximumFractionDigits: 0,
  }).format(harga);
};

let quantity = 0;

form.addEventListener("submit", async (e) => {
  e.preventDefault();
  simpanButton.disabled = true;
  try {
    const response = await fetch(`/meja/${noMeja}`, {
      method: "POST",
      body: JSON.stringify({
        produk_id: selectedProduk.id,
        catatan: notesInput.value,
        quantity: Number(quantityInput.value),
      }),
      headers: {
        "X-CSRF-Token": csrfToken,
        "Redirect-Route": `/meja/${noMeja}/cart`,
      },
    });
    if (!response.ok) {
      console.log(response);
      throw new Error("Gagal menambahkan pesanan");
    }
    window.location.href = response.url;
  } catch (error) {
    console.error(error);
    alert("Gagal menambahkan pesanan. Silakan coba kembali.");
  } finally {
    simpanButton.disabled = false;
  }
});

// Increment
document.getElementById("button_increment").addEventListener("click", () => {
  quantity++;

  quantityElement.textContent = quantity;
  quantityInput.value = quantity;

  simpanButton.disabled = quantity === selectedProduk.qty;
});

// Decrement
document.getElementById("button_decrement").addEventListener("click", () => {
  if (quantity <= 0) return;

  quantity--;
  quantityElement.textContent = quantity;
  quantityInput.value = quantity;

  simpanButton.disabled = quantity === selectedProduk.qty || quantity === 0;
});

notesInput.addEventListener("input", (e) => {
  if (selectedProduk.qty === 0) return;
  simpanButton.disabled = e.target.value === selectedProduk.catatan;
});

const csrfToken = document.querySelector('meta[name="csrf-token"]').content;
const noMeja = document.querySelector('meta[name="nomor-meja"]').content;

hapusButton.addEventListener("click", async () => {
  hapusButton.disabled = true;
  try {
    const response = await fetch(`/meja/${noMeja}/${selectedProduk.id}`, {
      method: "DELETE",
      headers: {
        "X-CSRF-Token": csrfToken,
        "Redirect-Route": `/meja/${noMeja}/cart`,
      },
    });
    if (!response.ok) {
      console.log(response);
      throw new Error("Gagal menghapus pesanan");
    }
    window.location.href = response.url;
  } catch (error) {
    console.error(error);
    alert("Gagal menghapus pesanan. Silakan coba kembali.");
  } finally {
    hapusButton.disabled = false;
  }
});

//
const addMenu = document.getElementById("add-menu");

function openAddMenu(produk) {
  console.log(selectedProduk);
  const url = new URL(window.location.href);

  url.searchParams.set("id", produk.id);
  url.hash = "add-menu";

  history.pushState({}, "", url);

  addMenu.classList.add("active");
  document.body.classList.add("overflow-hidden");

  selectedProduk = produk;
  quantity = selectedProduk.qty;

  // Isi informasi produk
  produkNama.textContent = selectedProduk.nama;
  produkDeskripsi.textContent = selectedProduk.deskripsi;
  produkHarga.textContent = formatRupiah(selectedProduk.harga);
  if (selectedProduk.gambar[0].filepath) {
    produkThumbnail.src = `/static/uploads/${selectedProduk.gambar[0].filepath}`;
    produkThumbnail.alt = "product image";
  } else {
    produkThumbnail.src = "/static/img/placeholder.svg";
    produkThumbnail.alt = "placeholder image";
  }

  quantityElement.textContent = selectedProduk.qty;
  quantityInput.value = selectedProduk.qty;
  notesInput.value = selectedProduk.catatan;

  if (selectedProduk.qty == 0) {
    hapusButton.disabled = true;
  }
}

function closeAddMenu() {
  console.log("closing addmenu");

  document.getElementById("add-menu").classList.remove("active");

  document.body.classList.remove("overflow-hidden");

  history.replaceState(
    {},
    "",
    window.location.pathname + window.location.search,
  );
}

document.getElementById("close_page").addEventListener("click", closeAddMenu);

window.addEventListener("popstate", () => {
  const url = new URL(window.location.href);

  const isOpenAddMenu = url.hash === "#add-menu";
  const isOpenCarousel = url.hash === "#carousel";

  document.getElementById("add-menu").classList.toggle("active", isOpenAddMenu);

  document
    .getElementById("modal_image_carousel")
    .classList.toggle("active", isOpenCarousel);

  document.body.classList.toggle(
    "overflow-hidden",
    isOpenAddMenu || isOpenCarousel,
  );
});
