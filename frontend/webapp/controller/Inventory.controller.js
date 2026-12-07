sap.ui.define([
  "pos/sap/controller/Base.controller",
  "sap/ui/model/json/JSONModel"
], function (Base, JSONModel) {
  "use strict";

  return Base.extend("pos.sap.controller.Inventory", {
    onInit: function () {
      this.getView().setModel(new JSONModel({
        warehouses: [], items: [], openings: [], warehouseId: 1
      }), "inv");
      this.getOwnerComponent().getRouter().getRoute("inventory").attachPatternMatched(this._onMatched, this);
    },

    _onMatched: function () {
      if (!this.ensureAuth()) return;
      var that = this;
      this.api("/warehouses").then(function (wh) {
        that.getView().getModel("inv").setProperty("/warehouses", wh);
        that.loadStock(1);
      });
      this.api("/inventory/openings").then(function (o) {
        that.getView().getModel("inv").setProperty("/openings", o);
      });
    },

    loadStock: function (whId) {
      var that = this;
      this.getView().getModel("inv").setProperty("/warehouseId", whId);
      this.api("/inventory?warehouseId=" + whId).then(function (items) {
        items.forEach(function (it) { it.newQty = it.quantity; });
        that.getView().getModel("inv").setProperty("/items", items);
      }).catch(that.showError.bind(that));
    },

    onWhChange: function (oEvent) {
      this.loadStock(parseInt(oEvent.getSource().getSelectedKey(), 10));
    },

    onSaveOpening: function () {
      var that = this;
      var m = this.getView().getModel("inv");
      var items = m.getProperty("/items") || [];
      var lines = items.map(function (it) {
        return {
          productId: it.productId,
          quantity: it.newQty,
          unitCost: it.unitCost,
          sku: it.sku,
          name: it.name
        };
      });
      this.api("/inventory/openings", {
        method: "POST",
        body: JSON.stringify({
          warehouseId: m.getProperty("/warehouseId"),
          notes: "Apertura inventario POS",
          lines: lines
        })
      }).then(function (res) {
        that.toast("Apertura " + res.docNumber + " guardada");
        that._onMatched();
      }).catch(this.showError.bind(this));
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
