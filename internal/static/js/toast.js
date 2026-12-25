class Toast {
  constructor() {
    this.container = document.getElementById("toast-container");
    this.element = null;
    this.timeout = null;

    this.configs = {
      success: {
        icon: "fa-circle-check",
        color: "text-green-600",
        bg: "bg-green-100",
      },
      error: {
        icon: "fa-circle-xmark",
        color: "text-red-600",
        bg: "bg-red-100",
      },
      warning: {
        icon: "fa-triangle-exclamation",
        color: "text-amber-600",
        bg: "bg-amber-100",
      },
      info: {
        icon: "fa-circle-info",
        color: "text-blue-600",
        bg: "bg-blue-100",
      },
    };
  }

  show({
    type = "info",
    title = "",
    message = "",
    submessage = "",
    duration = 5000,
  } = {}) {
    if (!this.container) return;

    // Hapus toast sebelumnya jika masih ada.
    this.remove();

    const config = this.configs[type] || this.configs.info;

    const toast = document.createElement("div");

    toast.className = `
      pointer-events-auto flex items-start gap-3 p-4
      bg-white border border-gray-200 rounded-lg shadow-lg
      opacity-0 translate-x-5
      transition-all duration-500 ease-in-out
    `;

    const icon = document.createElement("div");
    icon.className = `
      flex shrink-0 items-center justify-center
      w-9 h-9 rounded-full ${config.bg} ${config.color}
    `;

    const iconElement = document.createElement("i");
    iconElement.className = `fa-solid ${config.icon}`;
    icon.appendChild(iconElement);

    const content = document.createElement("div");
    content.className = "flex-1 min-w-0";

    if (title) {
      const heading = document.createElement("p");
      heading.className = "font-semibold text-sm text-gray-800";
      heading.textContent = title;
      content.appendChild(heading);
    }

    const description = document.createElement("p");
    description.className =
      "text-sm text-gray-500 break-words whitespace-pre-line";
    description.textContent = message;
    content.appendChild(description);

    const submessageDiv = document.createElement("p");
    submessageDiv.className = "text-sm text-gray-500 break-words mt-2";
    submessageDiv.textContent = submessage;
    content.appendChild(submessageDiv);

    const close = document.createElement("button");
    close.type = "button";
    close.className = "text-gray-400 hover:text-gray-700";
    close.innerHTML = "&times;";
    close.setAttribute("aria-label", "Tutup notifikasi");

    close.addEventListener("click", () => this.remove());

    toast.append(icon, content, close);
    this.container.appendChild(toast);

    this.element = toast;

    requestAnimationFrame(() => {
      requestAnimationFrame(() => {
        toast.classList.remove("opacity-0", "translate-x-5");
        toast.classList.add("opacity-100", "translate-x-0");
      });
    });

    if (duration > 0) {
      this.timeout = setTimeout(() => this.remove(), duration);
    }

    return this;
  }

  remove() {
    clearTimeout(this.timeout);
    this.timeout = null;

    if (!this.element) return;

    const toast = this.element;
    this.element = null;

    toast.classList.remove("opacity-100", "translate-x-0");
    toast.classList.add("opacity-0", "translate-x-5");

    setTimeout(() => toast.remove(), 500);
  }
}
