package licensing

import (
	"encoding/json"
	"time"
)

// Funciones de la licencia y sus condiciones (contrato §4.1), adaptadas del verificador de referencia
// `contracts/licencias/v1/verify/features.go` (etiqueta v1.1.1), con sus mismos motivos: los archivos de prueba
// los usan como resultado esperado (feature_cases de vectors.json).
//
// La única función de la V1.1 es «cloud» (ADEL POS Cloud; en AD-EL POS, «Reportes en línea»). No cambia nada de la
// operación local: ningún estado ni cupo depende de ella.

// FeatureCloud es la clave de la función ADEL POS Cloud (§4.1 y §11.5).
const FeatureCloud = "cloud"

// Orígenes que firma el servidor de licencias (§4.1). Son informativos: un origen que AD-EL POS no conoce no
// cambia cómo se evalúa la función.
const (
	FeatureSourcePlan  = "plan"
	FeatureSourceAddon = "addon"
)

// Resultado de evaluar una función (§4.1). El texto es estable: los archivos de prueba lo usan como resultado
// esperado. Solo «active» y «grace» son una función activa.
const (
	FeatureActive         = "active"          // activa, antes de su «until»
	FeatureGrace          = "grace"           // activa, dentro de su propia tolerancia
	FeatureLicenseRevoked = "license_revoked" // inactiva: la licencia no está activa (condición 1)
	FeatureLicenseExpired = "license_expired" // inactiva: la licencia está vencida (condición 2)
	FeatureNotInFeatures  = "not_in_features" // inactiva: la clave no está en «features» (condición 3)
	FeatureWithoutTerms   = "without_terms"   // inactiva: la clave no está en «feature_terms» (condición 3)
	FeatureMalformedTerms = "malformed_terms" // inactiva: su condición está mal formada (condición 3)
	FeatureExpired        = "expired"         // inactiva: llegó a «until» + su tolerancia (condición 4)
)

// FeatureTerm es la condición de una función, tal como llegó en «feature_terms».
type FeatureTerm struct {
	// WellFormed es falso si falta o sobra un campo, si alguno tiene otro tipo, si «source» está vacío, si «until»
	// no tiene el formato de la §3 o si «grace_days» no está entre 0 y 30. Con WellFormed falso, los demás campos
	// quedan en cero (a diferencia de la referencia, que conserva lo que pudo leer): así nadie muestra ni usa un
	// dato de una condición mal formada.
	WellFormed bool
	Source     string    // informativo: «plan», «addon» u otro texto no vacío
	Until      time.Time // instante exclusivo
	GraceDays  int64     // tolerancia propia de la función, en días de 86 400 s
}

// GraceLimit es el fin exclusivo de la función: until + grace_days × 86 400 s.
func (term FeatureTerm) GraceLimit() time.Time {
	return term.Until.Add(time.Duration(term.GraceDays) * 24 * time.Hour)
}

// FeatureResult dice si una función está activa y qué condición lo decidió (uno de los motivos de arriba).
type FeatureResult struct {
	Active bool
	Reason string
}

// featureTerms lee «feature_terms». Debe ser un objeto: si falta, es null o es una lista, la licencia se rechaza
// por contenido inválido. Lo que haya adentro nunca la rechaza: cada condición se guarda con su clave, bien
// formada o no.
func (r *contentReader) featureTerms(field string) map[string]FeatureTerm {
	inner, ok := r.object(field)
	if !ok {
		return nil
	}
	terms := make(map[string]FeatureTerm, len(inner.fields))
	for key, value := range inner.fields {
		terms[key] = parseFeatureTerm(value)
	}
	return terms
}

// parseFeatureTerm revisa una condición (§4.1): está bien formada solo con exactamente «source» (texto no vacío),
// «until» (instante válido según la §3) y «grace_days» (entero de 0 a 30). «source» puede ser cualquier texto no
// vacío, porque es informativo: un valor que este cliente no conoce no apaga la función. Si algo no cumple, la
// condición queda mal formada, sin error: la licencia se acepta y solo esa función queda inactiva.
func parseFeatureTerm(value json.RawMessage) FeatureTerm {
	var fields map[string]json.RawMessage
	if isNull(value) || json.Unmarshal(value, &fields) != nil || fields == nil {
		return FeatureTerm{}
	}
	reader := contentReader{fields: fields}
	term := FeatureTerm{
		Source:    reader.text("source"),
		Until:     reader.instant("until"),
		GraceDays: reader.integer("grace_days", 0, 30),
	}
	// Los tres campos son obligatorios: si están los tres y no hay más, no sobra ninguno.
	term.WellFormed = reader.err == nil && len(fields) == 3 && term.Source != ""
	if !term.WellFormed {
		return FeatureTerm{}
	}
	return term
}

// EvaluateFeature aplica la regla de «función activa» de la §4.1 a una licencia ya verificada (nunca nil). now es
// el instante de la evaluación: en AD-EL POS, el ahora_efectivo de la §5.6 (EffectiveNow), nunca el reloj local
// solo.
//
// No sabe qué funciones existen. Quien la usa pregunta solo por las que conoce (en V1.1, FeatureCloud) e ignora
// las demás claves, sin habilitarlas para nada.
func EvaluateFeature(license *License, name string, now time.Time) FeatureResult {
	// 1. La licencia es válida (quien llama ya la verificó) y su estado es «active».
	if license.LicenseStatus != "active" {
		return FeatureResult{Reason: FeatureLicenseRevoked}
	}
	// 2. Su estado temporal es vigente o tolerancia en ese mismo instante. now ya es el ahora efectivo, así que no
	// se compara con la última hora confiable otra vez.
	if TemporalState(license, now, nil) == StateExpired {
		return FeatureResult{Reason: FeatureLicenseExpired}
	}
	// 3. La clave está en «features» con true y en «feature_terms» con una condición bien formada.
	if !license.Features[name] {
		return FeatureResult{Reason: FeatureNotInFeatures}
	}
	term, found := license.FeatureTerms[name]
	if !found {
		return FeatureResult{Reason: FeatureWithoutTerms}
	}
	if !term.WellFormed {
		return FeatureResult{Reason: FeatureMalformedTerms}
	}
	// 4. ahora < until + grace_days × 86 400 s.
	if !now.Before(term.GraceLimit()) {
		return FeatureResult{Reason: FeatureExpired}
	}
	if now.Before(term.Until) {
		return FeatureResult{Active: true, Reason: FeatureActive}
	}
	return FeatureResult{Active: true, Reason: FeatureGrace}
}

// --- Etapa L2, Fase E: la función tal como la muestra AD-EL POS ----------------------------------------------------

// FeatureStatus es una función de la licencia vigente en un instante: si está activa, qué condición lo decidió (los
// motivos de EvaluateFeature) y su condición firmada, para mostrarla. Solo Active decide si la función está activa;
// Term es informativo.
type FeatureStatus struct {
	Active bool
	Reason string
	// Term es la condición firmada, solo si la clave está en «features» y su condición está bien formada. Con una
	// condición mal formada o sin ella es nil: nadie muestra datos de una condición que no vale (L2-D7). Con la licencia
	// revocada o vencida se conserva (la función está inactiva, pero la condición es la que se firmó).
	Term *FeatureTerm
}

// EvaluateFeatureStatus evalúa una función de una licencia ya verificada (nunca nil) con EvaluateFeature, en el
// instante now (en AD-EL POS, el ahora efectivo de la §5.6), y agrega su condición firmada.
func EvaluateFeatureStatus(license *License, name string, now time.Time) FeatureStatus {
	result := EvaluateFeature(license, name, now)
	status := FeatureStatus{Active: result.Active, Reason: result.Reason}
	if license.Features[name] {
		if term, found := license.FeatureTerms[name]; found && term.WellFormed {
			status.Term = &term
		}
	}
	return status
}
