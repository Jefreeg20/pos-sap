sap.ui.define([
  "pos/sap/controller/Base.controller",
  "sap/ui/model/json/JSONModel"
], function (Base, JSONModel) {
  "use strict";

  return Base.extend("pos.sap.controller.Documents", {
    onInit: function () {
      this.getView().setModel(new JSONModel({ list: [] }), "doc");
      this.getOwnerComponent().getRouter().getRoute("documents").attachPatternMatched(this._onMatched, this);
    },

    _onMatched: function () {
      if (!this.ensureAuth()) return;
      this.loadDocs("");
    },

    loadDocs: function (type) {
      var that = this;
      var q = type ? ("?type=" + type) : "";
      this.api("/documents" + q).then(function (list) {
        that.getView().getModel("doc").setProperty("/list", list || []);
      }).catch(that.showError.bind(that));
    },

    onFilter: function (oEvent) {
      var key = oEvent.getSource().getSelectedKey();
      this.loadDocs(key === "all" ? "" : key);
    },

    onTicket: function (oEvent) {
      var id = oEvent.getSource().getBindingContext("doc").getProperty("id");
      this.getOwnerComponent().getRouter().navTo("ticket", { id: String(id) });
    },

    onGoHome: function () { this.getOwnerComponent().getRouter().navTo("home"); },
    onGoPOS: function () { this.getOwnerComponent().getRouter().navTo("pos"); },
    onGoCash: function () { this.getOwnerComponent().getRouter().navTo("cash"); },
    onGoPayments: function () { this.getOwnerComponent().getRouter().navTo("payments"); },
    onGoReturns: function () { this.getOwnerComponent().getRouter().navTo("returns"); },
    onGoInventory: function () { this.getOwnerComponent().getRouter().navTo("inventory"); },
    onGoDocuments: function () { this.getOwnerComponent().getRouter().navTo("documents"); }
  });
});
