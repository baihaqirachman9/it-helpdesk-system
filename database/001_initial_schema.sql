failed to get console mode for stdout: The handle is invalid.
--
-- PostgreSQL database dump
--

\restrict 185WEWYlXbGlUTXMS9JYx8pUWD1YRwDT7thsIcMsaoEjPeO0QSp1Kc74fNJMLj4

-- Dumped from database version 16.16
-- Dumped by pg_dump version 16.16

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: ticket_priority; Type: TYPE; Schema: public; Owner: admin_helpdesk
--

CREATE TYPE public.ticket_priority AS ENUM (
    'low',
    'medium',
    'high',
    'critical'
);


ALTER TYPE public.ticket_priority OWNER TO admin_helpdesk;

--
-- Name: ticket_status; Type: TYPE; Schema: public; Owner: admin_helpdesk
--

CREATE TYPE public.ticket_status AS ENUM (
    'open',
    'in_progress',
    'pending',
    'resolved',
    'closed'
);


ALTER TYPE public.ticket_status OWNER TO admin_helpdesk;

--
-- Name: user_role; Type: TYPE; Schema: public; Owner: admin_helpdesk
--

CREATE TYPE public.user_role AS ENUM (
    'admin',
    'agent',
    'employee'
);


ALTER TYPE public.user_role OWNER TO admin_helpdesk;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: categories; Type: TABLE; Schema: public; Owner: admin_helpdesk
--

CREATE TABLE public.categories (
    id bigint NOT NULL,
    name character varying(100) NOT NULL,
    sla_hours integer NOT NULL
);


ALTER TABLE public.categories OWNER TO admin_helpdesk;

--
-- Name: categories_id_seq; Type: SEQUENCE; Schema: public; Owner: admin_helpdesk
--

CREATE SEQUENCE public.categories_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.categories_id_seq OWNER TO admin_helpdesk;

--
-- Name: categories_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: admin_helpdesk
--

ALTER SEQUENCE public.categories_id_seq OWNED BY public.categories.id;


--
-- Name: departments; Type: TABLE; Schema: public; Owner: admin_helpdesk
--

CREATE TABLE public.departments (
    id bigint NOT NULL,
    code character varying(20) NOT NULL,
    name character varying(100) NOT NULL
);


ALTER TABLE public.departments OWNER TO admin_helpdesk;

--
-- Name: departments_id_seq; Type: SEQUENCE; Schema: public; Owner: admin_helpdesk
--

CREATE SEQUENCE public.departments_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.departments_id_seq OWNER TO admin_helpdesk;

--
-- Name: departments_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: admin_helpdesk
--

ALTER SEQUENCE public.departments_id_seq OWNED BY public.departments.id;


--
-- Name: ticket_logs; Type: TABLE; Schema: public; Owner: admin_helpdesk
--

CREATE TABLE public.ticket_logs (
    id bigint NOT NULL,
    ticket_id bigint NOT NULL,
    user_id bigint NOT NULL,
    action character varying(255) NOT NULL,
    created_at timestamp with time zone DEFAULT now()
);


ALTER TABLE public.ticket_logs OWNER TO admin_helpdesk;

--
-- Name: ticket_logs_id_seq; Type: SEQUENCE; Schema: public; Owner: admin_helpdesk
--

CREATE SEQUENCE public.ticket_logs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.ticket_logs_id_seq OWNER TO admin_helpdesk;

--
-- Name: ticket_logs_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: admin_helpdesk
--

ALTER SEQUENCE public.ticket_logs_id_seq OWNED BY public.ticket_logs.id;


--
-- Name: ticket_replies; Type: TABLE; Schema: public; Owner: admin_helpdesk
--

CREATE TABLE public.ticket_replies (
    id bigint NOT NULL,
    ticket_id bigint NOT NULL,
    user_id bigint NOT NULL,
    message text NOT NULL,
    is_internal_note boolean DEFAULT false,
    created_at timestamp with time zone DEFAULT now()
);


ALTER TABLE public.ticket_replies OWNER TO admin_helpdesk;

--
-- Name: ticket_replies_id_seq; Type: SEQUENCE; Schema: public; Owner: admin_helpdesk
--

CREATE SEQUENCE public.ticket_replies_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.ticket_replies_id_seq OWNER TO admin_helpdesk;

--
-- Name: ticket_replies_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: admin_helpdesk
--

ALTER SEQUENCE public.ticket_replies_id_seq OWNED BY public.ticket_replies.id;


--
-- Name: tickets; Type: TABLE; Schema: public; Owner: admin_helpdesk
--

CREATE TABLE public.tickets (
    id bigint NOT NULL,
    ticket_number character varying(25) NOT NULL,
    user_id bigint NOT NULL,
    assigned_to bigint,
    category_id bigint NOT NULL,
    subject character varying(200) NOT NULL,
    description text NOT NULL,
    priority public.ticket_priority DEFAULT 'low'::public.ticket_priority NOT NULL,
    status public.ticket_status DEFAULT 'open'::public.ticket_status NOT NULL,
    attachment_path character varying(255),
    sla_deadline timestamp with time zone NOT NULL,
    resolved_at timestamp with time zone,
    closed_at timestamp with time zone,
    rating smallint,
    feedback text,
    created_at timestamp with time zone DEFAULT now()
);


ALTER TABLE public.tickets OWNER TO admin_helpdesk;

--
-- Name: tickets_id_seq; Type: SEQUENCE; Schema: public; Owner: admin_helpdesk
--

CREATE SEQUENCE public.tickets_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.tickets_id_seq OWNER TO admin_helpdesk;

--
-- Name: tickets_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: admin_helpdesk
--

ALTER SEQUENCE public.tickets_id_seq OWNED BY public.tickets.id;


--
-- Name: users; Type: TABLE; Schema: public; Owner: admin_helpdesk
--

CREATE TABLE public.users (
    id bigint NOT NULL,
    department_id bigint,
    name character varying(150) NOT NULL,
    email character varying(150) NOT NULL,
    password_hash character varying(255) NOT NULL,
    role public.user_role DEFAULT 'employee'::public.user_role NOT NULL,
    is_active boolean DEFAULT true
);


ALTER TABLE public.users OWNER TO admin_helpdesk;

--
-- Name: users_id_seq; Type: SEQUENCE; Schema: public; Owner: admin_helpdesk
--

CREATE SEQUENCE public.users_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.users_id_seq OWNER TO admin_helpdesk;

--
-- Name: users_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: admin_helpdesk
--

ALTER SEQUENCE public.users_id_seq OWNED BY public.users.id;


--
-- Name: categories id; Type: DEFAULT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.categories ALTER COLUMN id SET DEFAULT nextval('public.categories_id_seq'::regclass);


--
-- Name: departments id; Type: DEFAULT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.departments ALTER COLUMN id SET DEFAULT nextval('public.departments_id_seq'::regclass);


--
-- Name: ticket_logs id; Type: DEFAULT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.ticket_logs ALTER COLUMN id SET DEFAULT nextval('public.ticket_logs_id_seq'::regclass);


--
-- Name: ticket_replies id; Type: DEFAULT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.ticket_replies ALTER COLUMN id SET DEFAULT nextval('public.ticket_replies_id_seq'::regclass);


--
-- Name: tickets id; Type: DEFAULT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.tickets ALTER COLUMN id SET DEFAULT nextval('public.tickets_id_seq'::regclass);


--
-- Name: users id; Type: DEFAULT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.users ALTER COLUMN id SET DEFAULT nextval('public.users_id_seq'::regclass);


--
-- Name: categories categories_pkey; Type: CONSTRAINT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.categories
    ADD CONSTRAINT categories_pkey PRIMARY KEY (id);


--
-- Name: departments departments_code_key; Type: CONSTRAINT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.departments
    ADD CONSTRAINT departments_code_key UNIQUE (code);


--
-- Name: departments departments_pkey; Type: CONSTRAINT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.departments
    ADD CONSTRAINT departments_pkey PRIMARY KEY (id);


--
-- Name: ticket_logs ticket_logs_pkey; Type: CONSTRAINT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.ticket_logs
    ADD CONSTRAINT ticket_logs_pkey PRIMARY KEY (id);


--
-- Name: ticket_replies ticket_replies_pkey; Type: CONSTRAINT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.ticket_replies
    ADD CONSTRAINT ticket_replies_pkey PRIMARY KEY (id);


--
-- Name: tickets tickets_pkey; Type: CONSTRAINT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.tickets
    ADD CONSTRAINT tickets_pkey PRIMARY KEY (id);


--
-- Name: tickets tickets_ticket_number_key; Type: CONSTRAINT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.tickets
    ADD CONSTRAINT tickets_ticket_number_key UNIQUE (ticket_number);


--
-- Name: users users_email_key; Type: CONSTRAINT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_email_key UNIQUE (email);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: idx_tickets_number; Type: INDEX; Schema: public; Owner: admin_helpdesk
--

CREATE INDEX idx_tickets_number ON public.tickets USING btree (ticket_number);


--
-- Name: idx_tickets_sla; Type: INDEX; Schema: public; Owner: admin_helpdesk
--

CREATE INDEX idx_tickets_sla ON public.tickets USING btree (sla_deadline);


--
-- Name: ticket_logs ticket_logs_ticket_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.ticket_logs
    ADD CONSTRAINT ticket_logs_ticket_id_fkey FOREIGN KEY (ticket_id) REFERENCES public.tickets(id) ON DELETE CASCADE;


--
-- Name: ticket_logs ticket_logs_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.ticket_logs
    ADD CONSTRAINT ticket_logs_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id);


--
-- Name: ticket_replies ticket_replies_ticket_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.ticket_replies
    ADD CONSTRAINT ticket_replies_ticket_id_fkey FOREIGN KEY (ticket_id) REFERENCES public.tickets(id) ON DELETE CASCADE;


--
-- Name: ticket_replies ticket_replies_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.ticket_replies
    ADD CONSTRAINT ticket_replies_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id);


--
-- Name: tickets tickets_assigned_to_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.tickets
    ADD CONSTRAINT tickets_assigned_to_fkey FOREIGN KEY (assigned_to) REFERENCES public.users(id);


--
-- Name: tickets tickets_category_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.tickets
    ADD CONSTRAINT tickets_category_id_fkey FOREIGN KEY (category_id) REFERENCES public.categories(id);


--
-- Name: tickets tickets_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.tickets
    ADD CONSTRAINT tickets_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id);


--
-- Name: users users_department_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: admin_helpdesk
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_department_id_fkey FOREIGN KEY (department_id) REFERENCES public.departments(id) ON DELETE SET NULL;


--
-- PostgreSQL database dump complete
--

\unrestrict 185WEWYlXbGlUTXMS9JYx8pUWD1YRwDT7thsIcMsaoEjPeO0QSp1Kc74fNJMLj4
