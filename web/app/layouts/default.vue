<script setup lang="ts">
const links = [
  { to: '/', label: 'Work' },
  { to: '/payouts', label: 'Payouts' },
  { to: '/labors', label: 'Labor' },
  { to: '/rates', label: 'Rates' },
  { to: '/kyc', label: 'KYC' },
]
const route = useRoute()
const isCurrent = (to: string) => (to === '/' ? route.path === '/' : route.path.startsWith(to))

const { notice } = useNotice()
// A popover can sit above an open form, which the page itself can't
const noticeArea = useTemplateRef('noticeArea')
watch(notice, async (now) => {
  await nextTick()
  noticeArea.value?.hidePopover()
  if (now) noticeArea.value?.showPopover()
})
</script>

<template>
  <div class="shell">
    <header class="spine no-print">
      <NuxtLink to="/" class="name">Pravya <span>labor register</span></NuxtLink>
      <nav aria-label="Main">
        <NuxtLink
          v-for="link in links" :key="link.to" :to="link.to"
          :class="{ current: isCurrent(link.to) }"
          :aria-current="isCurrent(link.to) ? 'page' : undefined"
        >
          {{ link.label }}
        </NuxtLink>
      </nav>
    </header>
    <main><slot /></main>

    <ConfirmDialog />
    <div ref="noticeArea" popover="manual" class="notice-area" role="status" aria-live="polite">
      <p v-if="notice" :key="notice.id" class="notice" :class="{ bad: notice.bad }">{{ notice.text }}</p>
    </div>
  </div>
</template>

<style scoped>
.shell { min-height: 100dvh; display: grid; grid-template-columns: 12rem minmax(0, 1fr); }
.spine {
  position: sticky;
  top: 0;
  height: 100dvh;
  background: var(--cloth);
  border-right: 5px solid var(--cloth-deep);
  color: #fff;
  padding: 1.75rem 0;
}
.name {
  display: block;
  padding: 0 1.25rem;
  margin-bottom: 2rem;
  color: #fff;
  text-decoration: none;
  font-size: 1.6rem;
  line-height: 1.05;
  font-weight: 700;
  font-stretch: 120%;
}
.name span { display: block; font-size: 1.05rem; font-weight: 400; font-stretch: 100%; }
nav a {
  display: block;
  padding: .6rem 1.25rem;
  color: #fff;
  text-decoration: none;
  font-size: 1.15rem;
}
nav a:hover { background: var(--cloth-deep); }
nav a.current { background: var(--desk); color: var(--cloth-deep); font-weight: 620; margin-right: -5px; }
main { padding: 2rem clamp(1rem, 3vw, 2.75rem) 4rem; max-width: 92rem; }

.notice-area { inset: auto 0 1.5rem; margin: 0 auto; padding: 0; border: 0; background: none; width: max-content; max-width: calc(100vw - 2rem); }
.notice { background: var(--ink); color: #fff; padding: .7rem 1.1rem; border-radius: 5px; }
.notice.bad { background: var(--bad); }

@media screen and (max-width: 760px) {
  .shell { display: block; padding-bottom: 4rem; }
  .spine { position: static; height: auto; border: 0; padding: .7rem 0; }
  .name { margin: 0; padding: 0 1rem; font-size: 1.25rem; }
  .name span { display: inline; font-size: 1.05rem; }
  nav {
    position: fixed;
    inset: auto 0 0;
    z-index: 10;
    display: grid;
    grid-template-columns: repeat(5, 1fr);
    background: var(--cloth);
    padding-bottom: env(safe-area-inset-bottom);
  }
  nav a { display: grid; place-items: center; min-height: 3.5rem; padding: 0; font-size: 1.05rem; }
  nav a.current { margin: 0; }
  main { padding-top: 1.25rem; }
  .notice-area { bottom: 4.5rem; }
}
@media print {
  .shell { display: block; }
  main { padding: 0; max-width: none; }
  .notice-area { display: none; }
}
</style>
