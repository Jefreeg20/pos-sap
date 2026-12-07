sap.ui.define([
  "sap/ui/core/mvc/Controller",
  "sap/m/MessageBox"
], function (Controller, MessageBox) {
  "use strict";

  return Controller.extend("pos.sap.controller.Login", {
    onLogin: function () {
      var user = this.byId("user").getValue();
      var pass = this.byId("pass").getValue();
      var that = this;
      var comp = this.getOwnerComponent();

      fetch("/api/auth/login", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ username: user, password: pass })
      }).then(function (r) { return r.json().then(function (b) {
        if (!r.ok) throw new Error(b.error || "Login fallido");
        return b;
      });       }).then(function (data) {
        localStorage.setItem("posToken", data.token);
        var user = data.user || {};
        user.initials = ((user.fullName || user.username || "U").trim().split(/\s+/).map(function (p) {
          return p.charAt(0);
        }).join("") || "U").substring(0, 2).toUpperCase();
        comp.getModel("app").setProperty("/token", data.token);
        comp.getModel("app").setProperty("/user", user);
        that.getOwnerComponent().getRouter().navTo("home");
      }).catch(function (e) {
        MessageBox.error(e.message);
      });
    }
  });
});
