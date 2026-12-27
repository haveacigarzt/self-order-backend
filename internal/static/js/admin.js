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

const navContainer = document.getElementById("nav-container");
const navLinks = navContainer.querySelectorAll('a[href^="#grup-"]');
const sections = document.querySelectorAll('[id^="grup-"]');

let active = "";

const observer = new IntersectionObserver(
  (entries) => {
    entries.forEach((entry) => {
      if (entry.isIntersecting) {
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
      }
    });
  },
  {
    rootMargin: "-64px 0px -60% 0px",
    threshold: 0,
  },
);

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

const addMenu = document.getElementById("add-menu");
const closeModalButton = document.getElementById("button_close_modal");
const openModalButton = document.getElementById("button_open_modal");

window.addEventListener("popstate", () => {
  const url = new URL(window.location.href);

  const isOpenAddMenu = url.hash === "#add-menu";

  addMenu.classList.toggle("active", isOpenAddMenu);

  document.body.classList.toggle("overflow-hidden", isOpenAddMenu);
});

function openAddMenu() {
  const url = new URL(window.location.href);

  url.hash = "add-menu";

  history.pushState({}, "", url);

  addMenu.classList.add("active");
  document.body.classList.add("overflow-hidden");
}

function closeAddMenu() {
  addMenu.classList.remove("active");

  document.body.classList.remove("overflow-hidden");

  history.replaceState(
    {},
    "",
    window.location.pathname + window.location.search,
  );
}

openModalButton.addEventListener("click", () => {
  openAddMenu();
});

closeModalButton.addEventListener("click", () => {
  closeAddMenu();
});

const diskonInput = document.getElementById("diskon");
const hargaAwalInput = document.getElementById("harga_awal");
const hargaDiv = document.getElementById("harga");

const formatter = new Intl.NumberFormat("id-ID", {
  style: "currency",
  currency: "IDR",
  maximumFractionDigits: 0,
});

function updateHarga() {
  const hargaNormal = Number(hargaAwalInput.value) || 0;
  const diskon = Number(diskonInput.value) || 0;
  const diskonNormal = diskon > 90 ? 90 : diskon;
  diskonInput.value = diskonNormal;

  const hargaJual = Math.round((hargaNormal * (100 - diskonNormal)) / 100);

  hargaDiv.textContent = formatter.format(hargaJual);
}

hargaAwalInput.addEventListener("input", updateHarga);
diskonInput.addEventListener("input", updateHarga);
