'use strict';
const express = require('express');
const router = express.Router();

// @link-spec [[rule_a]] want: block
router.get('/users/:id', auth, async (req, res, next) => {
  try { res.json(await find(req.params.id)); } catch (e) { next(e); }
});

// @link-spec [[rule_a]] want: validate
function validate(input) {
  return /^[a-z]{2,}\/(\d+)$/i.test(input) ? input.split('/') : null;
}

// @link-spec [[rule_a]] want: module.exports
module.exports = {
  router,
  // @link-spec [[rule_a]] want: handler
  handler(req, res) { res.end(); },
  // @link-spec [[rule_a]] want: module.exports
  nested: { deep: { fn: (a) => a * 2, n: 1 } },
  limits: { max: 10 },
};
