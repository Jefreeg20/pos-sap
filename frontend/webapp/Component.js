sap.ui.define([
  "sap/ui/core/UIComponent",
  "sap/ui/model/json/JSONModel",
  "pos/sap/model/models"
], function (UIComponent, JSONModel, models) {
  "use strict";

  return UIComponent.extend("pos.sap.Component", {
    metadata: {
      manifest: "json"
    },

    init: function () {
      UIComponent.prototype.init.apply(this, arguments);

      this.setModel(models.createDeviceModel(), "device");
      this.setModel(new JSONModel({
        user: null,
        token: localStorage.getItem("posToken") || "",
        cashSession: null,
        cart: [],
        customer: null,
        warehouseId: 1,
        registerId: 1,
        b1Live: {
          enabled: false,
          connected: false,
          label: "SAP …",
          state: "None",
          latencyMs: 0,
          companyDB: "",
          message: ""
        }
      }), "app");

      this.getRouter().initialize();

      var token = localStorage.getItem("posToken");
      if (token) {
        this._restoreSession(token);
      }
    },

    _restoreSession: function (token) {
      var that = this;
      fetch("/api/auth/me", {
        headers: { Authorization: "Bearer " + token }
      }).then(function (r) {
        if (!r.ok) throw new Error("sesión");
        return r.json();
      }).then(function (user) {
        user.initials = ((user.fullName || user.username || "U").trim().split(/\s+/).map(function (p) {
          return p.charAt(0);
        }).join("") || "U").substring(0, 2).toUpperCase();
        that.getModel("app").setProperty("/user", user);
        that.getModel("app").setProperty("/token", token);
      }).catch(function () {
        localStorage.removeItem("posToken");
        that.getModel("app").setProperty("/token", "");
      });
    },

    api: function (path, options) {
      options = options || {};
      options.headers = Object.assign({
        "Content-Type": "application/json",
        Authorization: "Bearer " + (this.getModel("app").getProperty("/token") || "")
      }, options.headers || {});
      return fetch("/api" + path, options).then(function (r) {
        return r.json().then(function (body) {
          if (!r.ok) {
            throw new Error(body.error || ("Error " + r.status));
          }
          return body;
        });
      });
    }
  });
});
