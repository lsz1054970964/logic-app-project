enum LogicMode {
  propositional,
  fol,
  mixed,
}

extension LogicModeLabel on LogicMode {
  String get label {
    switch (this) {
      case LogicMode.propositional:
        return 'Prop';
      case LogicMode.fol:
        return 'FOL';
      case LogicMode.mixed:
        return 'Mixed';
    }
  }

  String get storageValue {
    switch (this) {
      case LogicMode.propositional:
        return 'propositional';
      case LogicMode.fol:
        return 'fol';
      case LogicMode.mixed:
        return 'mixed';
    }
  }

  static LogicMode fromStorageValue(String? value) {
    switch (value) {
      case 'propositional':
        return LogicMode.propositional;
      case 'fol':
        return LogicMode.fol;
      case 'mixed':
      default:
        return LogicMode.mixed;
    }
  }
}