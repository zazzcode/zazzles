package langjs

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

const disclosureApp = "import express from 'express'; const app=express();\n"
const disclosureSequelize = `
import {Model, DataTypes} from 'sequelize';
import crypto from 'node:crypto';
export class Listing extends Model {}
export class Principal extends Model {}
export class Catalog extends Model {}
export class Sibling extends Model {}
Principal.init({ label: DataTypes.STRING, proof: { set(v) { this.setDataValue('proof', crypto.createHash('sha256').update(v).digest('hex')) } } }, {});
Sibling.init({ proof: DataTypes.STRING }, {});
Catalog.belongsTo(Listing, {as:'listing'});
Listing.belongsTo(Principal, {as:'custodian'});
Listing.belongsTo(Sibling, {as:'sibling'});
`

func disclosureFixture(t *testing.T, files map[string]string) []analysis.CandidateUse {
	t.Helper()
	root := t.TempDir()
	for file, text := range files {
		writeSource(t, root, file, text)
	}
	r, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	var uses []analysis.CandidateUse
	for _, u := range r.Uses {
		if u.Authorization != nil && len(u.Authorization.ResponseFields) > 0 {
			uses = append(uses, u)
		}
	}
	return uses
}

func TestResponseDisclosureAssociation(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"Sequelize nested include", map[string]string{"models.ts": disclosureSequelize,
			"server.ts": disclosureApp + `import {Catalog,Listing,Principal} from './models';
app.get('/listing', async (req,res)=>{const results=await Catalog.findAll({attributes:['name'],include:[{ model:Listing, as:'listing',include:[{model:Principal, as:'custodian'}]}]}); const alias=results; res.status(200).json({results:alias});});`},
			[]string{"results", "listing", "custodian", "proof"}},
		{"Sequelize callback", map[string]string{"models.ts": disclosureSequelize,
			"server.ts": disclosureApp + `import {Listing,Principal} from './models';
app.get('/listing', (req,res)=>Listing.findAll({include:[{model:Principal,as:'custodian'}]}).then(rows=>res.json(rows))); `},
			[]string{"custodian", "proof"}},
		{"Next.js global response", map[string]string{"models.ts": disclosureSequelize,
			"package.json": `{"dependencies":{"next":"15.2.2"}}`,
			"app/results/route.ts": `import {Listing,Principal} from '../../models';
export async function GET(){ const rows=await Listing.findAll({include:[{model:Principal,as:'custodian'}]}); return Response.json(rows); }`},
			[]string{"custodian", "proof"}},
		{"Prisma schema relation", map[string]string{"server.ts": disclosureApp + disclosurePrismaFixture + `
app.get('/listing', async (req,res)=>{const entries=await db.listing.findMany({include:{custodian:true}});res.json(entries)});`,
			"prisma/schema.prisma": disclosurePrismaSchema},
			[]string{"custodian", "proof"}},
		{"Mongoose schema population", map[string]string{"server.ts": disclosureApp + disclosureMongooseFixture + `
app.get('/listing', async (req,res)=>{const entries=await Listing.find({}).populate('custodian');res.json(entries)});`},
			[]string{"custodian", "proof"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			uses := disclosureFixture(t, tc.files)
			if len(uses) != 1 {
				t.Fatalf("got %d disclosures, want one", len(uses))
			}
			u := uses[0]
			selection, err := analysispacks.Select(u)
			if err != nil {
				t.Fatal(err)
			}
			u.Components = selection
			material, err := analysispacks.ForUse(u)
			if err != nil || !slices.Equal(material.Questions, analysispacks.ResponseDisclosureQuestions()) {
				t.Fatalf("disclosure assessment material: %v", err)
			}
			p := u.Authorization.ResponseFields[0]
			if !slices.Equal(p.Path, tc.want) || p.StorageKey != u.Authorization.SecurityFields[0].StorageKey ||
				len(u.Completeness.Evidence["credential_role"]) < 2 || len(u.Completeness.Evidence["response_binding"]) != 1 ||
				len(u.Completeness.Blockers) != 0 {
				t.Fatalf("unexpected path or evidence: %+v blockers=%+v", p, u.Completeness.Blockers)
			}
		})
	}
}

const disclosurePrismaSchema = `
model Principal {
  id Int @id
  label String
  proof String
  listings Listing[]
}
model Listing {
  id Int @id
  ownerId Int
  custodian Principal @relation(fields: [ownerId], references: [id])
}
`
const disclosurePrismaFixture = `
import {PrismaClient} from '@prisma/client'; import bcrypt from 'bcrypt';
const db=new PrismaClient();
app.post('/verify', async (req,res)=>{const row=await db.principal.findUnique({where:{id:1}});res.json(await bcrypt.compare(req.body.input,row.proof));});
`
const disclosureMongooseFixture = `
import mongoose from 'mongoose';
import crypto from 'node:crypto';
const proof=new mongoose.Schema({label:String,proof:{type:String,set:v=>crypto.createHash('sha256').update(v).digest('hex')}});
const Principal=mongoose.model('Principal',proof);
const Listing=mongoose.model('Listing',new mongoose.Schema({custodian:{type:mongoose.Schema.Types.ObjectId,ref:'Principal'}}));
`

func TestResponseDisclosureAssociationProjection(t *testing.T) {
	for _, tc := range []struct{ name, models, body string }{
		{"Sequelize include projection", disclosureSequelize, `const rows=await Listing.findAll({include:[{model:Principal,as:'custodian',attributes:['label']}]});res.json(rows)`},
		{"Sequelize default scope", replaceDisclosureFixture(disclosureSequelize, "}, {});\nSibling", "}, {defaultScope:{attributes:{exclude:['proof']}}});\nSibling"), `res.json(await Listing.findAll({include:[{model:Principal,as:'custodian'}]}))`},
		{"Sequelize serializer", replaceDisclosureFixture(disclosureSequelize, "class Principal extends Model {}", "class Principal extends Model {toJSON(){return {label:this.label}}}"), `res.json(await Listing.findAll({include:[{model:Principal,as:'custodian'}]}))`},
		{"Mongoose serializer", replaceDisclosureFixture(disclosureMongooseFixture, "digest('hex')}});", "digest('hex')}}, {toJSON:{transform(doc,ret){return {label:ret.label}}}});"), `res.json(await Listing.find({}).populate('custodian'))`},
		{"Response projection", disclosureSequelize, `const rows=await Listing.findAll({include:[{model:Principal,as:'custodian'}]});res.json(rows.map(row=>({label:row.custodian.label})))`},
		{"Prisma nested select", disclosurePrismaFixture, `res.json(await db.listing.findMany({include:{custodian:{select:{label:true}}}}))`},
		{"Mongoose field selection", disclosureMongooseFixture, `res.json(await Listing.find({}).populate('custodian','label'))`},
		{"Mongoose schema exclusion", replaceDisclosureFixture(disclosureMongooseFixture, "type:String,set", "type:String,select:false,set"), `res.json(await Listing.find({}).populate('custodian'))`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if uses := disclosureFixture(t, disclosureRouteFiles(tc.models, tc.body)); len(uses) != 0 {
				t.Fatalf("protected projection yielded %d disclosure records", len(uses))
			}
		})
	}
}

func TestResponseDisclosureProjectionOverrides(t *testing.T) {
	for _, tc := range []struct {
		name, models, body string
		want               []string
	}{
		{"Explicit unscoping", replaceDisclosureFixture(disclosureSequelize, "}, {});\nSibling", "}, {defaultScope:{attributes:{exclude:['proof']}}});\nSibling"),
			`res.json(await Listing.findAll({include:[{model:Principal.unscoped(),as:'custodian'}]}))`, []string{"custodian", "proof"}},
		{"Selected and renamed field bypasses serializer", replaceDisclosureFixture(disclosureSequelize, "class Listing extends Model {}", "class Listing extends Model {toJSON(){return {label:this.label}}}"),
			`const rows=await Listing.findAll({include:[{model:Principal,as:'custodian'}]});res.json({value:rows[0].custodian.proof})`, []string{"value"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			uses := disclosureFixture(t, disclosureRouteFiles(tc.models, tc.body))
			if len(uses) != 1 || !slices.Equal(uses[0].Authorization.ResponseFields[0].Path, tc.want) {
				t.Fatalf("expected one disclosure at path %v, got %+v", tc.want, uses)
			}
		})
	}
}

func TestResponseDisclosureAssociationBasis(t *testing.T) {
	for _, tc := range []struct{ name, body string }{
		{"model queried but unused", `await Listing.findAll({include:[{model:Principal,as:'custodian'}]});res.end()`},
		{"same field name on a different model", `res.json(await Listing.findAll({include:[{model:Sibling,as:'sibling'}]}))`},
		{"unrelated response API", `const sink={json(){}};sink.json(await Listing.findAll({include:[{model:Principal,as:'custodian'}]}))`},
		{"unrelated model API", `const fake={findAll(){return []}};res.json(await fake.findAll({include:[Principal]}))`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if uses := disclosureFixture(t, disclosureRouteFiles(disclosureSequelize, tc.body)); len(uses) != 0 {
				t.Fatalf("unverified flow yielded %d disclosure records", len(uses))
			}
		})
	}
	u := disclosureFixture(t, disclosureRouteFiles(disclosureSequelize,
		`res.json(await Listing.findAll({include:[{model:Principal,as:'custodian',attributes:options()}]}))`))
	if len(u) != 1 || len(u[0].Completeness.Blockers) == 0 {
		t.Fatal("dynamic projection should retain a Review record")
	}
}

func disclosureRouteFiles(models, body string) map[string]string {
	files := map[string]string{"prisma/schema.prisma": disclosurePrismaSchema}
	if strings.Contains(models, "PrismaClient") || strings.Contains(models, "import mongoose") {
		files["server.ts"] = disclosureApp + models
	} else {
		files["models.ts"] = models
		files["server.ts"] = disclosureApp + "import {Listing,Principal,Sibling} from './models';"
	}
	files["server.ts"] += "\napp.get('/listing', async (req,res)=>{" + body + "});"
	return files
}

func replaceDisclosureFixture(fixture, old, new string) string {
	return strings.Replace(fixture, old, new, 1)
}
