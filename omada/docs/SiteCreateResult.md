# SiteCreateResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The ID of the created site. | [optional] 
**SiteId** | Pointer to **string** | The ID of the created site. This field is kept for compatibility and is planned to be deprecated. Use id instead. | [optional] 

## Methods

### NewSiteCreateResult

`func NewSiteCreateResult() *SiteCreateResult`

NewSiteCreateResult instantiates a new SiteCreateResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSiteCreateResultWithDefaults

`func NewSiteCreateResultWithDefaults() *SiteCreateResult`

NewSiteCreateResultWithDefaults instantiates a new SiteCreateResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SiteCreateResult) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SiteCreateResult) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SiteCreateResult) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SiteCreateResult) HasId() bool`

HasId returns a boolean if a field has been set.

### GetSiteId

`func (o *SiteCreateResult) GetSiteId() string`

GetSiteId returns the SiteId field if non-nil, zero value otherwise.

### GetSiteIdOk

`func (o *SiteCreateResult) GetSiteIdOk() (*string, bool)`

GetSiteIdOk returns a tuple with the SiteId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSiteId

`func (o *SiteCreateResult) SetSiteId(v string)`

SetSiteId sets SiteId field to given value.

### HasSiteId

`func (o *SiteCreateResult) HasSiteId() bool`

HasSiteId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


