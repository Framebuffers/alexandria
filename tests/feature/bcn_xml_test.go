package feature_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/framebuffers/alexandria/bcn"
)

// Made-up text in the shape of the norm XML service, with notes inline (esquemaTipo=cNotas).
const bcnNormXML = `<?xml version="1.0" encoding="UTF-8"?>
<Norma xmlns="http://www.leychile.cl/esquemas" normaId="1000001" fechaVersion="2026-11-27" derogado="no derogado" esTratado="no tratado" SchemaVersion="1.0">
  <Identificador fechaPublicacion="2026-11-27" fechaPromulgacion="2026-11-20">
    <TiposNumeros><TipoNumero><Tipo>Lei</Tipo><Numero>S/N</Numero></TipoNumero></TiposNumeros>
    <Organismos><Organismo>MINISTERIO DE PRUEBA</Organismo></Organismos>
  </Identificador>
  <Metadatos>
    <TituloNorma>LEY DE PRUEBA</TituloNorma>
    <Materias><Materia>Una</Materia><Materia>Otra</Materia></Materias>
    <IdentificacionFuente>Diario Oficial</IdentificacionFuente>
    <NumeroFuente>123</NumeroFuente>
  </Metadatos>
  <Encabezado fechaVersion="2026-11-27" derogado="no derogado"><Texto>LEY DE PRUEBA</Texto></Encabezado>
  <EstructurasFuncionales>
    <EstructuraFuncional idParte="10" fechaVersion="2026-11-27" derogado="no derogado" tipoParte="Capítulo" transitorio="no transitorio">
      <Texto>Capítulo I</Texto>
      <Metadatos><NombreParte presente="no"> </NombreParte><TituloParte presente="si">TÍTULO DE PRUEBA</TituloParte></Metadatos>
      <EstructurasFuncionales>
        <EstructuraFuncional idParte="11" fechaVersion="2027-01-02" derogado="derogado" tipoParte="Artículo" transitorio="transitorio">
          <Texto>Artículo 1.- Texto de<Nota>Nota de prueba D.O. 01.01.2000</Nota> prueba.</Texto>
          <Metadatos><NombreParte presente="si">00001</NombreParte><TituloParte presente="no"/></Metadatos>
        </EstructuraFuncional>
      </EstructurasFuncionales>
    </EstructuraFuncional>
  </EstructurasFuncionales>
  <Promulgacion fechaVersion="2026-11-27" derogado="no derogado"><Texto>Santiago</Texto></Promulgacion>
</Norma>`

func TestNormXMLReadsServiceSevensShape(t *testing.T) {
	var n bcn.NormXML
	if err := xml.Unmarshal([]byte(bcnNormXML), &n); err != nil {
		t.Fatal(err)
	}

	if n.ID != 1000001 || n.VersionDate.Format("2006-01-02") != "2026-11-27" || n.Repealed || n.Treaty {
		t.Errorf("root: %+v", n)
	}
	if got := n.Identifier.Numbers; len(got) != 1 || got[0].Type != bcn.NormOldLaw || got[0].Number != "S/N" {
		t.Errorf("numbers: %+v", got)
	}
	if n.Metadata.Title != "LEY DE PRUEBA" || len(n.Metadata.Subjects) != 2 || n.Metadata.SourceNumber != "123" {
		t.Errorf("metadata: %+v", n.Metadata)
	}

	chapter := n.Parts[0]
	if chapter.ID != 10 || chapter.Kind != bcn.PartChapter || chapter.Name.Present || !chapter.Title.Present || chapter.Title.Value != "TÍTULO DE PRUEBA" {
		t.Errorf("chapter: %+v", chapter)
	}

	article := chapter.Children[0]
	if article.ID != 11 || article.Kind != bcn.PartArticle || !article.Repealed || !article.Transitory {
		t.Errorf("article: %+v", article)
	}
	if article.VersionDate.Format("2006-01-02") != "2027-01-02" {
		t.Errorf("each part has its own version date: %v", article.VersionDate)
	}
	if got := strings.Join(strings.Fields(article.Text.Body), " "); got != "Artículo 1.- Texto de prueba." {
		t.Errorf("body should leave the notes out: %q", got)
	}
	if len(article.Text.Notes) != 1 || article.Text.Notes[0] != "Nota de prueba D.O. 01.01.2000" {
		t.Errorf("notes: %q", article.Text.Notes)
	}
}
