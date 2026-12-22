<template>
  <div>
    <!-- @link-spec [[rule_a]] want: block -->
    <p v-if="a < b">{{ msg }}</p>
  </div>
</template>

<script>
import { mapState } from 'vuex'

// @link-spec [[rule_a]] want: default export
export default {
  name: 'Old',
  props: { a: Number, b: { type: Number, default: 0 } },
  data() {
    return { msg: 'x' }
  },
  computed: {
    ...mapState(['user']),
    // @link-spec [[rule_a]] want: computed.total
    total() { return this.a + this.b },
  },
  methods: {
    // @link-spec [[rule_a]] want: methods.save
    async save(payload) {
      await this.$api.post('/x', { ...payload })
    },
    // @link-spec [[rule_a]] want: methods.reset
    reset: function () { this.msg = '' },
  },
  // @link-spec [[rule_a]] want: mounted
  mounted() { this.save({}) },
}
</script>
