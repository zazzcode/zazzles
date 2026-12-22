function requireLogin(req, res, next) { if (!req.user) { return res.status(401).end(); } next(); }
function adminOnly(req, res, next) { if (!req.user.admin) { return res.status(403).end(); } next(); }
function rateLimit(req, res, next) { if (req.ip === '1.2.3.4') { return res.status(429).end(); } next(); }
function audit(req, res, next) { console.log(req.path); next(); }
module.exports = { requireLogin, audit, adminOnly, rateLimit };
