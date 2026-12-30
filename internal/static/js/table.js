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

let observer;
let active = "";

const navContainer = document.getElementById("nav-container");
const navMain = document.getElementById("nav-main");
const searchContainer = document.getElementById("search-container");
const sections = document.querySelectorAll('[id^="grup-"]');

function initObserver() {
  const navContainer = document.getElementById("nav-container");

  if (!navContainer) return;

  const navLinks = navContainer.querySelectorAll('a[href^="#grup-"]');
  const sections = document.querySelectorAll('[id^="grup-"]');

  // Hentikan observer sebelumnya.
  observer?.disconnect();

  observer = new IntersectionObserver(
    (entries) => {
      entries.forEach((entry) => {
        if (!entry.isIntersecting) return;

        active = entry.target.id;

        const activeLink = navContainer.querySelector(`[href="#${active}"]`);

        activeLink?.scrollIntoView({
          behavior: "smooth",
          block: "nearest",
          inline: "center",
        });

        navLinks.forEach((link) => {
          link.classList.toggle(
            "active",
            link.getAttribute("href") === `#${active}`,
          );
        });
      });
    },
    {
      rootMargin: "-64px 0px -60% 0px",
      threshold: 0,
    },
  );

  sections.forEach((section) => observer.observe(section));
}

// Inisialisasi pertama kali.
initObserver();

const navObserver = new IntersectionObserver(
  ([entry]) => {
    navMain.classList.toggle("bg-white", !entry.isIntersecting);
    navMain.classList.toggle("bg-neutral-100", entry.isIntersecting);
  },
  {
    threshold: 0,
  },
);

const sentinel = document.getElementById("nav-sentinel");
navObserver.observe(sentinel);

sections.forEach((section) => {
  observer.observe(section);
});

const buttonBackToTop = document.getElementById("button_back_to_top");
buttonBackToTop.addEventListener("click", () => {
  window.scrollTo({ top: 0, behavior: "smooth" });
});

const backToTop = document.getElementById("back_to_top");

const checkScroll = () => {
  const show =
    window.innerHeight + window.scrollY >=
    document.documentElement.scrollHeight - 50;

  backToTop.classList.toggle("hidden", !show);
};

window.addEventListener("scroll", checkScroll);
window.addEventListener("resize", checkScroll);

checkScroll();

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
const modalProdukStok = document.getElementById("modal_produk_stok");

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
  if (
    quantity + 1 > selectedProduk.maksimal_order_produk ||
    quantity + 1 > selectedProduk.stok
  ) {
    return;
  }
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
    const response = await fetch(`/meja/${noMeja}/cart/${selectedProduk.id}`, {
      method: "DELETE",
      headers: {
        "X-CSRF-Token": csrfToken,
        "X-Requested-With": "XMLHttpRequest",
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

function openAddMenu(produk, reserved) {
  if (reserved) return;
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
  modalProdukStok.textContent = selectedProduk.stok;
  produkHarga.textContent = formatRupiah(selectedProduk.harga);
  if (selectedProduk.gambar[0].filepath) {
    produkThumbnail.src = `/static/uploads/${selectedProduk.gambar[0].filepath}`;
    produkThumbnail.alt = "product image";
  } else {
    produkThumbnail.src = "https://placehold.co/50";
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
  // console.log("closing addmenu");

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

document.addEventListener("click", (e) => {
  const card = e.target.closest(".produk-card");

  if (!card) return;

  try {
    const encoded = card.dataset.produk;
    const reserved = card.classList.contains("disabled-card");
    const produk = JSON.parse(atob(encoded));

    openAddMenu(produk, reserved);
  } catch (error) {
    console.error("Gagal membaca data produk:", error);
  }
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
        class="aspect-square object-cover mx-auto w-full md:w-auto md:h-full"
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

const sidebar = document.getElementById("sidebar");
const sidebarPanel = document.getElementById("sidebar-panel");
const sidebarOverlay = document.getElementById("sidebar-overlay");

const openSidebarButton = document.getElementById("open-sidebar");
const closeSidebarButton = document.getElementById("close-sidebar");

function openSidebar() {
  sidebar.classList.remove("invisible");

  // Beri kesempatan browser menerapkan visibility
  requestAnimationFrame(() => {
    sidebarPanel.classList.remove("-translate-x-full");
    sidebarOverlay.classList.remove("opacity-0");
  });

  document.body.classList.add("overflow-hidden");
}

function closeSidebar() {
  sidebarPanel.classList.add("-translate-x-full");
  sidebarOverlay.classList.add("opacity-0");

  // Tunggu animasi selesai sebelum menyembunyikan sidebar
  setTimeout(() => {
    sidebar.classList.add("invisible");
  }, 300);

  document.body.classList.remove("overflow-hidden");
}

openSidebarButton.addEventListener("click", openSidebar);
closeSidebarButton.addEventListener("click", closeSidebar);
sidebarOverlay.addEventListener("click", closeSidebar);

// Countdown pembayaran
const expiresDiv = document.getElementById("expires_countdown");
if (expiresDiv) {
  const expiresTime = new Date(expiresDiv.dataset.expires).getTime();

  const updateCountdown = () => {
    const remaining = expiresTime - Date.now();

    if (remaining <= 0) {
      expiresDiv.innerHTML = "00:00";
      clearInterval(countdownInterval);
      return;
    }

    const minutes = Math.floor(remaining / 60000);
    const seconds = Math.floor((remaining % 60000) / 1000);

    expiresDiv.innerHTML = `${String(minutes).padStart(2, "0")}:${String(seconds).padStart(2, "0")}`;
  };
  updateCountdown();

  const countdownInterval = setInterval(updateCountdown, 1000);
}

const filter = document.querySelector("select#view_by");
const nama = document.querySelector("input#nama_produk");
const sort = document.querySelector("select#sort");

function changeView(e) {
  const value = e.target.value;
  if (value === "true") {
    nama.value = "";
    navContainer.classList.remove("hidden");
    searchContainer.classList.add("hidden");
  } else {
    navContainer.classList.add("hidden");
    searchContainer.classList.remove("hidden");
  }
  refetchList();
}

function searchList(e) {
  const value = e.target.value;
  refetchList();
}

const produkList = document.getElementById("produk-list");

async function refetchList() {
  filter.disabled = true;
  sort.disabled = true;
  try {
    const params = new URLSearchParams({
      sort: sort.value,
      is_group: filter.value === "true",
      nama: nama.value,
    });
    const response = await fetch(`/mejafetch/${noMeja}?${params.toString()}`, {
      method: "GET",
      headers: {
        "X-Requested-With": "XMLHttpRequest",
      },
    });
    if (!response.ok) {
      throw new Error(`HTTP error: ${response.status}`);
    }
    const data = await response.json();
    // console.log(data);
    produkList.innerHTML = data.html;
    // Tunggu DOM selesai diperbarui.
    requestAnimationFrame(() => {
      initObserver();
    });
  } catch (error) {
    console.error(error);
    // Toast.show({
    //   type: "error",
    //   title: "Gagal!",
    //   message: "Terjadi kesalahan saat ambil data.",
    // });
  } finally {
    filter.disabled = false;
    sort.disabled = false;
  }
}
