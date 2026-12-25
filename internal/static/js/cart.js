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

//
const modal_image_carousel = document.getElementById("modal_image_carousel");

const markers = document.getElementById("carousel-markers");

function openImageCarousel() {
  console.log("open image carousel");
  const url = new URL(window.location.href);

  url.hash = "carousel";

  history.pushState({}, "", url);

  modal_image_carousel.classList.add("active");
  modal_image_carousel.parentElement.classList.add("overflow-hidden");

  const carousel = document.querySelector(".carousel");
  const track = document.getElementById("carousel-track");

  const prev = document.getElementById("prev");
  const next = document.getElementById("next");

  let inner = "";

  selectedProduk.gambar.forEach((gambar) => {
    if (!gambar.filepath) return;

    inner += `
    <div class="card">
      <img
        src="/static/uploads/${gambar.filepath}"
        alt=""
        class="aspect-square object-cover"
        draggable="false"
      >
    </div>`;
  });

  track.innerHTML = inner;

  const cards = track.querySelectorAll(".card");

  let currentIndex = 0;

  let startX = 0;
  let currentX = 0;
  let isDragging = false;
  let activePointerId = null;

  // =================================
  // 1. Buat marker
  // =================================

  cards.forEach((_, index) => {
    const marker = document.createElement("button");

    marker.type = "button";
    marker.className = "carousel-marker";

    marker.addEventListener("click", () => {
      goToSlide(index);
    });

    markers.appendChild(marker);
  });

  const markerItems = markers.querySelectorAll(".carousel-marker");

  // =================================
  // 2. Navigasi slide
  // =================================

  function goToSlide(index) {
    currentIndex = Math.max(0, Math.min(index, cards.length - 1));

    track.style.transform = `translateX(-${currentIndex * 100}%)`;

    markerItems.forEach((marker, i) => {
      marker.classList.toggle("active", i === currentIndex);
    });

    prev.disabled = currentIndex === 0;
    next.disabled = currentIndex === cards.length - 1;
  }

  // =================================
  // 3. Tombol navigasi
  // =================================

  prev.addEventListener("click", () => {
    goToSlide(currentIndex - 1);
  });

  next.addEventListener("click", () => {
    goToSlide(currentIndex + 1);
  });

  // =================================
  // 4. Mulai drag
  // =================================

  carousel.addEventListener("pointerdown", (e) => {
    if (e.pointerType === "mouse" && e.button !== 0) return;
    if (isDragging) return;

    startX = e.clientX;
    currentX = e.clientX;

    isDragging = true;
    activePointerId = e.pointerId;

    carousel.setPointerCapture(e.pointerId);

    track.classList.add("dragging");
  });

  // =================================
  // 5. Gerakkan carousel
  // =================================

  carousel.addEventListener("pointermove", (e) => {
    if (!isDragging || e.pointerId !== activePointerId) return;

    currentX = e.clientX;

    const distance = currentX - startX;
    const width = carousel.offsetWidth;

    let offset = -(currentIndex * width) + distance;

    // Batasi pergerakan pada awal dan akhir carousel
    if (currentIndex === 0 && distance > 0) {
      offset = distance * 0.3;
    }

    if (currentIndex === cards.length - 1 && distance < 0) {
      offset = -(currentIndex * width) + distance * 0.3;
    }

    track.style.transform = `translateX(${offset}px)`;
  });

  // =================================
  // 6. Selesaikan drag
  // =================================

  function endDrag(e) {
    if (!isDragging || e.pointerId !== activePointerId) return;

    const distance = currentX - startX;
    const threshold = carousel.offsetWidth * 0.2;

    isDragging = false;
    activePointerId = null;

    track.classList.remove("dragging");

    if (distance < -threshold) {
      goToSlide(currentIndex + 1);
    } else if (distance > threshold) {
      goToSlide(currentIndex - 1);
    } else {
      goToSlide(currentIndex);
    }
  }

  carousel.addEventListener("pointerup", endDrag);
  carousel.addEventListener("pointercancel", endDrag);

  // =================================
  // 7. Inisialisasi
  // =================================

  if (cards.length > 0) {
    goToSlide(0);
  } else {
    prev.disabled = true;
    next.disabled = true;
  }
}

function closeImageCarousel() {
  console.log("close image carousel");

  modal_image_carousel.classList.remove("active");
  modal_image_carousel.parentElement.classList.remove("overflow-hidden");

  history.replaceState(
    {},
    "",
    window.location.pathname + window.location.search,
  );
  markers.replaceChildren();
}

produkThumbnail.addEventListener("click", (e) => {
  const target = e.target;
  if (target.alt == "placeholder image") return;
  // console.log(selectedProduk);
  openImageCarousel();
});

const button_max_image = document.getElementById("button_max_image");
button_max_image.addEventListener("click", (e) => {
  const target = e.currentTarget.previousElementSibling;
  if (target.alt == "placeholder image") return;
  // console.log(selectedProduk);
  openImageCarousel();
});

document
  .getElementById("close_image_carousel")
  .addEventListener("click", closeImageCarousel);

const errToast = new Toast();

async function fetchHalamanPembayaran() {
  const url = `/meja/${noMeja}/pembayaranfetch`;
  try {
    const response = await fetch(url, {
      method: "GET",
      headers: {
        "X-Requested-With": "XMLHttpRequest",
      },
    });
    const data = await response.json();
    if (response.status === 409) {
      console.log(data.message);
      data.errors.forEach((item) => {
        console.log("Produk:", item);
        console.log("Diminta:", item.requested);
        console.log("Tersedia:", item.available);
        console.log("Harus dikurangi:", item.reduce_by);
        const button = document.getElementById(
          `button-kurangi-${item.produk_id}`,
        );
        button.classList.remove("hidden");
        button.textContent = `Kurangi ${item.reduce_by}`;
        button.dataset.reduce_by = item.reduce_by;
      });
      throw new Error("Insufficient stok");
    }
    console.log(data);
    window.location.href = data.url;
  } catch (error) {
    console.error(error);
    errToast.show({
      type: "error",
      title: "Stok tidak mencukupi!",
      duration: 0,
      message:
        "Produk yang kamu pesan saat ini tidak memiliki stok yang cukup karena sebagian stok sedang dipesan pelanggan lain.",
      submessage: "Kurangi atau tunggu beberapa saat.",
    });
  } finally {
  }
}

const total_div = document.getElementById("total_div");

const toast = new Toast();
async function kurangiQty(e, id, produk_nama) {
  const url = `/meja/${noMeja}/cart/${id}`;
  try {
    const response = await fetch(url, {
      method: "PATCH",
      headers: {
        "X-Requested-With": "XMLHttpRequest",
        "Content-Type": "application/json",
        "X-CSRF-Token": csrfToken,
      },
      body: JSON.stringify({
        reduce_by: Number(e.target.dataset.reduce_by),
      }),
    });
    if (!response.ok) {
      console.log(response);
      throw new Error("Gagal mengubah pesanan");
    }
    const data = await response.json();
    const button = document.getElementById(`button-kurangi-${data.produk_id}`);
    const qty = document.getElementById(`qty-${data.produk_id}`);
    button.classList.add("hidden");
    qty.textContent = data.qty_after;
    total_div.textContent = data.total_amount;
    toast.show({
      type: "success",
      title: "Berhasil menyimpan data",
      message: `Qty ${produk_nama} sekarang adalah ${data.qty_after}`,
    });
    errToast.remove();
  } catch (error) {
    toast.show({
      type: "error",
      title: "Gagal!",
      message: "Terjadi kesalahan saat update data.",
    });
  }
}
