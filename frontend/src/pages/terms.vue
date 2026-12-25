<script setup lang="ts">
import ProseLayout from '@/components/shared/ProseLayout.vue'
import { LEGAL_UPDATED, SITE_NAME } from '@/content/site'
// NOTE: starting-point text that matches how the product works today. It is not legal
// advice: have it reviewed (governing law, refund policy, operator details) before launch.

useSeoMeta({ title: 'Terms of use' })
</script>

<template>
  <ProseLayout title="Terms of use" :description="`Last updated ${LEGAL_UPDATED}`">
    <p>By using {{ SITE_NAME }} you agree to these terms. If you do not agree, please do not use the service.</p>

    <h2>Your account</h2>
    <p>
      You need an account to publish recipes, buy premium recipes and keep a library. Give accurate details, keep your
      password private, and tell us if you think someone else has used your account. You are responsible for what
      happens under it.
    </p>

    <h2>Your content</h2>
    <p>
      You keep ownership of the recipes, descriptions and photos you publish. By publishing them you give
      {{ SITE_NAME }} permission to store and display them on the service so that others can read and cook them. Only
      publish content you have the right to share, and do not publish anything unlawful, hateful, or that infringes
      someone else’s rights. We may remove content that breaks these terms.
    </p>

    <h2>Premium recipes and payments</h2>
    <ul>
      <li>Prices are shown in Ethiopian birr (ETB) and are set by the seller.</li>
      <li>Payments are processed by Chapa. We do not receive or store your card or mobile-money details.</li>
      <li>A recipe unlocks once we have confirmed the payment with Chapa and the amount matches the price.</li>
      <li>A purchase is for your personal use. Do not copy, resell or redistribute purchased recipes.</li>
      <li>If something goes wrong with a payment, contact us and we will look into it.</li>
    </ul>

    <h2>Acceptable use</h2>
    <p>
      Do not attempt to disrupt the service, access other people’s accounts or data, bypass payment or access controls,
      or use automated means to overload it.
    </p>

    <h2>Availability and liability</h2>
    <p>
      We work to keep {{ SITE_NAME }} available and accurate, but it is provided “as is”. Recipes are shared by the
      community: check ingredients for allergens and cook food safely. To the extent the law allows, we are not liable
      for indirect or consequential losses arising from your use of the service.
    </p>

    <h2>Changes</h2>
    <p>We may update these terms. The date above shows when they last changed; continuing to use the service means you accept the update.</p>
  </ProseLayout>
</template>
