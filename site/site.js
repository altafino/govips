const links = document.querySelectorAll(".nav a");
const sections = [...links].map((a) => document.querySelector(a.getAttribute("href"))).filter(Boolean);

function mark() {
  let current = sections[0];
  for (const section of sections) {
    if (section.getBoundingClientRect().top < 120) current = section;
  }
  for (const link of links) {
    link.classList.toggle("active", link.getAttribute("href") === "#" + current.id);
  }
}

document.addEventListener("scroll", mark, { passive: true });
mark();
