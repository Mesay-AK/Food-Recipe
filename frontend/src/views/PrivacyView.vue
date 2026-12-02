<script setup lang="ts">
import { RouterLink } from 'vue-router'
import ProseLayout from '@/components/shared/ProseLayout.vue'
import { LEGAL_UPDATED, SITE_NAME } from '@/content/site'
// NOTE: describes what the product actually stores today. Have it reviewed before launch
// and update it whenever data handling changes (new tables, analytics, third parties).
</script>

<template>
  <ProseLayout title="Privacy policy" :description="`Last updated ${LEGAL_UPDATED}`">
    <p>This explains what {{ SITE_NAME }} collects, why, and who else handles it.</p>

    <h2>What we collect</h2>
    <ul>
      <li><strong>Account:</strong> your name, email address and a password. The password is stored only as a one-way hash, never in readable form.</li>
      <li><strong>Content you publish:</strong> recipes, descriptions and photos. Photos are publicly viewable by design.</li>
      <li><strong>Purchases:</strong> which recipe you bought, the amount, its status and a payment reference.</li>
      <li><strong>Technical logs:</strong> each request’s time, path, response status, your IP address and, if signed in, your user id. We do not log query strings.</li>
    </ul>

    <h2>Cookies and browser storage</h2>
    <ul>
      <li>One cookie keeps you signed in. It is HttpOnly (scripts cannot read it) and strictly necessary.</li>
      <li>Your saved recipes and shopping list are kept in your browser’s local storage on your device. They are not sent to us.</li>
      <li>While you pay, a payment reference is kept in session storage for that tab so we can confirm your purchase when you return.</li>
      <li>We do not use advertising or analytics cookies.</li>
    </ul>

    <h2>How we use it</h2>
    <p>
      To run your account, show your content, process purchases, send the emails you trigger (welcome, purchase
      confirmation and password reset), keep the service secure and fix problems.
    </p>

    <h2>Who else handles your data</h2>
    <ul>
      <li><strong>Chapa</strong> processes payments and receives your email, name and the amount.</li>
      <li><strong>Cloudinary</strong> stores and delivers recipe photos.</li>
      <li>An <strong>email provider</strong> delivers our emails to you.</li>
    </ul>
    <p>We do not sell your personal data.</p>

    <h2>Your choices</h2>
    <p>
      You can remove your photos from the recipes you manage and clear saved recipes and your shopping list by
      clearing your browser data. To ask about the data we hold or to request deletion of your account, use the
      contact details on the <RouterLink :to="{ name: 'about' }">About page</RouterLink>; self-service account
      deletion is not available yet.
    </p>

    <h2>Changes</h2>
    <p>If this policy changes, the date above will change with it.</p>
  </ProseLayout>
</template>
