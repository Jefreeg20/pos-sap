sap.ui.define([
  "pos/sap/controller/Base.controller",
  "sap/ui/Device",
  "sap/m/ActionSheet",
  "sap/m/Button"
], function (Base, Device, ActionSheet, Button) {
  "use strict";

  return Base.extend("pos.sap.controller.Main", {
    onInit: function () {
      var router = this.getOwnerComponent().getRouter();
      router.attachRouteMatched(this._onRouteMatched, this);
      this.refreshCashSession();
      this._applyResponsiveShell();
      Device.resize.attachHandler(this._applyResponsiveShell, this);
      this._startB1LiveMonitor();
    },

    onExit: function () {
      Device.resize.detachHandler(this._applyResponsiveShell, this);
      if (this._b1LiveTimer) {
        clearInterval(this._b1LiveTimer);
        this._b1LiveTimer = null;
      }
    },

    _startB1LiveMonitor: function () {
      var that = this;
      this.refreshB1Live();
      if (this._b1LiveTimer) clearInterval(this._b1LiveTimer);
      this._b1LiveTimer = setInterval(function () {
        that.refreshB1Live();
      }, 12000);
    },

    refreshB1Live: function () {
      var app = this.getOwnerComponent().getModel("app");
      if (!app.getProperty("/token")) return Promise.resolve();
      var that = this;
      return this.api("/b1/live").then(function (live) {
        that._applyB1Live(live);
        return live;
      }).catch(function () {
        that._applyB1Live({
          enabled: true,
          connected: false,
          message: "Sin respuesta del POS/SAP",
          latencyMs: 0
        });
      });
    },

    _applyB1Live: function (live) {
      var app = this.getOwnerComponent().getModel("app");
      var connected = !!live.connected;
      var enabled = live.enabled !== false;
      var label = !enabled
        ? "SAP off"
        : (connected
          ? ("SAP online · " + (live.latencyMs || 0) + " ms")
          : "SAP offline");
      app.setProperty("/b1Live", {
        enabled: enabled,
        connected: connected,
        label: label,
        state: !enabled ? "None" : (connected ? "Success" : "Error"),
        latencyMs: live.latencyMs || 0,
        companyDB: live.companyDB || "",
        message: live.message || ""
      });
    },

    _applyResponsiveShell: function () {
      var toolPage = this.byId("toolPage");
      if (!toolPage) return;
      var narrow = Device.resize.width < 1024 || Device.system.phone;
      toolPage.setSideExpanded(!narrow);
    },

    _onRouteMatched: function (oEvent) {
      var name = oEvent.getParameter("name");
      if (name === "login") return;
      if (!this.ensureAuth()) return;
      var nav = this.byId("sideNav");
      if (nav && name !== "ticket") {
        nav.setSelectedKey(name);
      }
      // En móvil, cerrar menú al navegar
      if (Device.resize.width < 1024) {
        var tp = this.byId("toolPage");
        if (tp) tp.setSideExpanded(false);
      }
    },

    onHome: function () {
      this.getOwnerComponent().getRouter().navTo("home");
    },

    onToggleSide: function () {
      var tp = this.byId("toolPage");
      if (tp) {
        tp.setSideExpanded(!tp.getSideExpanded());
      }
    },

    onNavSelect: function (oEvent) {
      var key = oEvent.getParameter("item").getKey();
      if (key === "logout") {
        this.onLogout();
        return;
      }
      this.getOwnerComponent().getRouter().navTo(key);
    },

    onProfilePress: function (oEvent) {
      var that = this;
      var user = this.getOwnerComponent().getModel("app").getProperty("/user") || {};
      if (this._profileSheet) {
        this._profileSheet.destroy();
        this._profileSheet = null;
      }
      this._profileSheet = new ActionSheet({
        title: user.fullName || "Usuario",
        placement: "Bottom",
        buttons: [
          new Button({
            text: "Inicio",
            icon: "sap-icon://home",
            press: function () { that.onHome(); }
          }),
          new Button({
            text: "Cerrar sesión",
            icon: "sap-icon://log",
            type: "Reject",
            press: function () { that.onLogout(); }
          })
        ]
      });
      this.getView().addDependent(this._profileSheet);
      this._profileSheet.openBy(oEvent.getSource());
    }
  });
});
