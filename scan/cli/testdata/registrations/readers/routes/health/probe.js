function probe(req, res, next) { if (!req.query.host) return res.status(400).end(); next(); }
module.exports = { probe };
