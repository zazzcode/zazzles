const relay = require("relaykit");
const { exec } = require("child_process");
const { store } = require("storekit");
const app = relay();

// The callbacks that the driver takes hold the only problems of the function.
function readUser(req, res, next) {
  store.lookup("user", (err, user) => { exec("logger user " + req.headers["x-user"]); });
  store.lookup("cart", (err, cart) => { exec("logger cart " + req.headers["x-cart"]); });
  next();
}
app.get("/me", readUser, (req, res) => { res.send("me"); });
app.get("/cart", readUser, (req, res) => { res.send("cart"); });

// Its two callbacks are its own code: they are no two callers of it.
module.exports.warm = function warm(names) {
  store.lookup("a", (err, a) => { exec("logger a " + names[0]); });
  store.lookup("b", (err, b) => { exec("logger b " + names[1]); });
};
